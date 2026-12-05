package main

import (
	"bufio"
	"fmt"
	"log/slog"
	"net"
	"os"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		message := scanner.Text()
		slog.Info("Received message", "message", message)

		if _, err := fmt.Fprintf(conn, "+PONG\r\n"); err != nil {
			slog.Warn("Failed to write to connection", "err", err.Error())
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
