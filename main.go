package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	agent_pkg "hermes-windows-agent/internal/agent"
	"hermes-windows-agent/internal/config"
	"hermes-windows-agent/internal/service"
)

func main() {
	install := flag.Bool("install", false, "Install as Windows service")
	uninstall := flag.Bool("uninstall", false, "Uninstall Windows service")
	run := flag.Bool("run", false, "Run in foreground (debug mode)")
	status := flag.Bool("status", false, "Check service status")
	reconnect := flag.Bool("reconnect", false, "Drop tunnel and reconnect")
	flag.Parse()

	if *install {
		if err := service.Install(); err != nil {
			fmt.Fprintf(os.Stderr, "Install failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Service installed successfully.")
		return
	}

	if *uninstall {
		if err := service.Uninstall(); err != nil {
			fmt.Fprintf(os.Stderr, "Uninstall failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Service uninstalled successfully.")
		return
	}

	if *status {
		statusStr, err := service.Status()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Status check failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(statusStr)
		return
	}

	if *reconnect {
		runAgent()
		return
	}

	if *run {
		runAgent()
		return
	}

	runAgent()
}

func runAgent() {
	fmt.Printf("Hermes Windows Agent\n")
	fmt.Printf("  Gateway: %s\n", config.GatewayURL)
	fmt.Printf("  AgentID: %s\n", config.AgentID)
	fmt.Printf("  Token: %s\n", config.MachineToken[:8]+"...")

	a := agent_pkg.New()
	ctx := context.Background()
	if err := a.Run(ctx); err != nil {
		log.Fatalf("Agent exited with error: %v", err)
	}
}