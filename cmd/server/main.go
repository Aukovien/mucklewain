package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mucklewain/pkg/core"
	"mucklewain/pkg/listener"
)

func main() {
	fmt.Println("[*] starting mucklewain server...")

	manager := core.NewAgentManager()
	httpListener := &listener.HTTPListener{
		Port:    8080,
		Manager: manager,
	}

	// spin up listener non-blocking
	go func() {
		if err := httpListener.Start(); err != nil {
			fmt.Printf("[!] listener error: %v\n", err)
		}
	}()

	// catch interrupts for graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop
	fmt.Println("\n[*] caught signal, shutting down...")

	// todo: wire up context with timeout to listener.Stop() for active conns
	time.Sleep(1 * time.Second)
	fmt.Println("[*] server stopped.")
}
