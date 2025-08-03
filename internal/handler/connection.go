package handler

import (
	"bufio"
	"fmt"
	"net"
)

func (h *handler) HandleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Client disconnected.")
			return
		}
		fmt.Printf("Received: %s", message)

		_, err = conn.Write([]byte("Echo: " + message))
		if err != nil {
			fmt.Println("Failed to write to client:", err)
			return
		}
	}
}
