package main

import (
	"fmt"
	"log/slog"
	"net"
	"os"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 1024)
	for {
		_, err := conn.Read(buf)
		if err != nil {
			slog.Info("Connection closed")
			break
		}
		if _, err := conn.Write([]byte("+PONG\r\n")); err != nil {
			slog.Warn("Failed to write response", "err", err.Error())
		}
	}
}

func main() {
	listener, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			slog.Error("Error accepting connection", "err", err.Error())
			continue
		}
		go handleConnection(conn)
	}
}
