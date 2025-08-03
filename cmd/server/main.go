package main

import (
	"log"
	"os"

	"github.com/OhmSuphanat/go-pgpool/internal/server"
)

func main() {
	if err := server.Run(); err != nil {
		log.Fatalf("Run server error: %+v", err)
		os.Exit(1)
	}
}
