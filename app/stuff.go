package app

import (
	"bytes"
	"fmt"
	"github.com/labstack/gommon/log"
	"net"
	"os"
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
