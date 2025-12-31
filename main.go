package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"os"
)

func main() {
	addr := "127.0.0.1:1080"
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Printf("Failed to setup listener: %v\n", err)
		os.Exit(1)
	}
	defer listener.Close()

	fmt.Printf("SOCKS5 Proxy started on %s\n", addr)

	for {
		// Accept an incoming connection from your client
		client, err := listener.Accept()
		if err != nil {
			fmt.Printf("Accept error: %v\n", err)
			continue
		}

		go handleClient(client)
	}
}

func handleClient(client net.Conn) {
	defer client.Close()

	// Client sends: [VERSION (1 byte), NMETHODS (1 byte), METHODS (1-255 bytes)]
	header := make([]byte, 2)

	if _, err := io.ReadFull(client, header); err != nil {
		return
	}

	if header[0] != 0x05 {
		return
	}

	nmethods := int(header[1])
	methods := make([]byte, nmethods)
	if _, err := io.ReadFull(client, methods); err != nil {
		return
	}

	// Reply to client: [VERSION (0x05), SELECTED METHOD (0x00 for No Auth)]
	client.Write([]byte{0x05, 0x00})

	// Client sends: [VER, CMD, RSV (0x00), ATYP, DST.ADDR, DST.PORT]
	requestHeader := make([]byte, 4)
	if _, err := io.ReadFull(client, requestHeader); err != nil {
		return
	}

	if requestHeader[1] != 0x01 {
		return
	}

	atyp := requestHeader[3]
	var host string

	switch atyp {
	case 0x01: // IPv4 address
		ipBuf := make([]byte, 4)
		if _, err := io.ReadFull(client, ipBuf); err != nil {
			return
		}
		host = net.IP(ipBuf).String()
	case 0x03: // Domain name
		lenBuf := make([]byte, 1)
		if _, err := io.ReadFull(client, lenBuf); err != nil {
			return
		}
		nameLen := int(lenBuf[0])
		nameBuf := make([]byte, nameLen)
		if _, err := io.ReadFull(client, nameBuf); err != nil {
			return
		}
		host = string(nameBuf)
	default:
		return
	}

	portBuf := make([]byte, 2)
	if _, err := io.ReadFull(client, portBuf); err != nil {
		return
	}
	port := binary.BigEndian.Uint16(portBuf)
	targetAddr := fmt.Sprintf("%s:%d", host, port)

	target, err := net.Dial("tcp", targetAddr)
	if err != nil {
		client.Write([]byte{0x05, 0x01, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}
	defer target.Close()

	client.Write([]byte{0x05, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
	fmt.Printf("Proxying traffic to: %s\n", targetAddr)

	done := make(chan bool, 2)

	go func() {
		io.Copy(target, client)
		done <- true
	}()
	go func() {
		io.Copy(client, target)
		done <- true
	}()

	// Wait for either side to close and clean up
	<-done
}
