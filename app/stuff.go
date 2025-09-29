package app

import (
	"bytes"
	"fmt"
	"github.com/labstack/gommon/log"
	"golang.org/x/net/ipv4"
	"net"
	"os"
	"runtime"
)

func NetStuff() {
	if len(os.Args) <= 1 {
		fmt.Printf("Usage %s [host:port]\n", os.Args[0])
		return
	}
	addr, err := net.ResolveUDPAddr("udp", os.Args[1])
	if err != nil {
		log.Fatalf("Invalid address: %v", err)
	}

	conn, err := net.ListenUDP("udp", addr)

	if err != nil {
		log.Fatalf("Failed to connect UDP: %v", err)
		return
	}
	log.Info("UDP Connected")
	defer func() {
		_ = conn.Close()
	}()

	if runtime.GOOS == "windows" {
		// 使用ipv4包来加入组播组
		packetConn := ipv4.NewPacketConn(conn)

		// 获取所有网络接口
		interfaces, err := net.Interfaces()
		if err != nil {
			log.Fatalf("Failed to get network interfaces: %v", err)
		}

		// 尝试在所有接口上加入组播组
		joined := false
		for _, iface := range interfaces {
			// 跳过回环接口和未启用的接口
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}

			if err := packetConn.JoinGroup(&iface, addr); err != nil {
				log.Printf("Failed to join multicast group on interface %s: %v", iface.Name, err)
				continue
			}
			log.Printf("Joined multicast group on interface %s", iface.Name)
			joined = true
		}

		if !joined {
			log.Fatalf("Failed to join multicast group on any interface")
		}

		// 设置组播环回，允许本地接收自己发送的数据（可选）
		_ = packetConn.SetMulticastLoopback(true)
	}

	started := false
	//file, _ := os.Create("out.jpg")
	var imageBuffer Buffer
	for {
		buffer := make([]byte, 2048)
		length, _, err := conn.ReadFromUDP(buffer)
		if err != nil {
			continue
		}

		if !started {
			idx := bytes.Index(buffer[:length], []byte{0xff, 0xd8})
			if idx != -1 {
				imageBuffer.WriteBytes(buffer[idx:length])

				started = true
			}
		} else {
			imageBuffer.WriteBytes(buffer[14:length])
		}

		if started && length < 1414 {
			ChainImageData <- imageBuffer.GetBytes()
			imageBuffer.Fresh()
		}
	}
}
