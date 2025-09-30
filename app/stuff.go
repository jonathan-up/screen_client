package app

import (
	"fmt"
	"github.com/labstack/gommon/log"
	"golang.org/x/net/ipv4"
	"net"
	"os"
	"runtime"
	"sort"
)

func bytesToUint16(high, low byte) uint16 {
	return uint16(high)<<8 | uint16(low)
}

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

	count := uint16(0)
	started := false
	//file, _ := os.Create("out.jpg")
	var data4sort = make(map[uint16][]byte, 512)
	for {
		buffer := make([]byte, 2048)
		length, _, err := conn.ReadFromUDP(buffer)
		if err != nil {
			continue
		}

		if length < 14 {
			continue
		}

		header := buffer[:14]

		// 这两个字节是包的顺序？组成一个unsigned int16
		protoSort := bytesToUint16(header[10], header[11])

		if !started {
			//idx := bytes.Index(buffer[:length], []byte{0xff, 0xd8})
			//if idx != -1 {
			//	started = true
			//}
			if protoSort == 0 {
				data4sort[protoSort] = buffer[14:length]
				//imageBuffer.WriteBytes(buffer[14:length])
				started = true
				count++
			}
		} else {
			data4sort[protoSort] = buffer[14:length]
			count++
			//imageBuffer.WriteBytes(buffer[14:length])
		}

		if started && length < 1414 {
			//_ = os.WriteFile("out.png", imageBuffer.GetBytes(), 0777)
			keys := make([]uint16, 0)

			for u := range data4sort {
				keys = append(keys, u)
			}
			sort.Slice(keys, func(i, j int) bool {
				return keys[i] < keys[j]
			})

			var imageBuffer Buffer
			for _, k := range keys {
				imageBuffer.WriteBytes(data4sort[k])
			}

			// this last part
			// prptoSort is all count from sender
			if count-1 == protoSort {
				ChainImageData <- imageBuffer.GetBytes()
				imageBuffer.Fresh()
			} else {
				// lost?
				log.Infof("Lost: abs(%d)", count-1-protoSort)
				println()
			}
			count = 0
		}
	}
}
