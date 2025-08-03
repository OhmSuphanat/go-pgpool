package server

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/OhmSuphanat/go-pgpool/internal/handler"
	"github.com/OhmSuphanat/go-pgpool/property"
)

func Run() error {
	ctx := contextWithSignals(context.Background())
	property.Init()

	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", property.Get().Server.Port))
	if err != nil {
		panic(err)
	}
	defer listener.Close()
	handler := handler.New(listener)
	fmt.Printf("TCP server listening on port %v...\n", property.Get().Server.Port)

	done := make(chan struct{})

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				select {
				case <-ctx.Done():
					close(done)
					return
				default:
					log.Printf("Error accepting connection: %v", err)
					continue
				}
			}

			go handler.HandleConnection(conn)
		}
	}()

	<-ctx.Done()
	log.Println("Shutdown signal received. Closing server...")

	_ = listener.Close()

	// Optional: wait until the accept loop is done
	<-done
	log.Println("Server stopped gracefully.")
	return nil
}

func contextWithSignals(ctx context.Context) context.Context {
	ctx, cancel := context.WithCancel(ctx)

	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		<-stopChan
		cancel()
	}()
	return ctx
}
