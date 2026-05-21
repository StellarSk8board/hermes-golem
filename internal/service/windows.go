package service

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Install registers the agent as a Windows service
func Install() error {
	if runtime.GOOS != "windows" {
		return fmt.Errorf("install is only supported on Windows")
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("could not find executable: %w", err)
	}

	// Use sc.exe to create the service
	cmd := exec.Command("sc.exe", "create", "HermesWindowsAgent",
		"binPath=", exePath+" /service",
		"DisplayName=", "Hermes Windows Agent",
		"start=", "auto",
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("sc create failed: %w\n%s", err, string(out))
	}

	log.Printf("Service installed successfully")
	return nil
}

// Uninstall removes the Windows service
func Uninstall() error {
	if runtime.GOOS != "windows" {
		return fmt.Errorf("uninstall is only supported on Windows")
	}

	cmd := exec.Command("sc.exe", "delete", "HermesWindowsAgent")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("sc delete failed: %w\n%s", err, string(out))
	}

	log.Printf("Service uninstalled successfully")
	return nil
}

// Status checks the Windows service status
func Status() (string, error) {
	if runtime.GOOS != "windows" {
		return "not running (not Windows)", nil
	}

	cmd := exec.Command("sc.exe", "query", "HermesWindowsAgent")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("sc query failed: %w\n%s", err, string(out))
	}

	return string(out), nil
}

// GetConfigPath returns the config file path
func GetConfigPath() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(os.Getenv("PROGRAMDATA"), "HermesWindowsAgent", "agent.yaml")
	}
	return "/etc/hermes-agent/agent.yaml"
}