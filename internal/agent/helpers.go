package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hermes-windows-agent/internal/config"
	"hermes-windows-agent/internal/protocol"

	"gopkg.in/yaml.v3"
)

// getHostnameFromSystem returns the hostname
func getHostnameFromSystem() (string, error) {
	out, err := exec.Command("hostname").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// writeFile writes data to a file
func writeFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0644)
}

// readFile reads a file and returns its content
func readFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// listServices returns a list of Windows services
func listServices() ([]protocol.ServiceInfo, error) {
	out, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive",
		`Get-Service | Select-Object Name,DisplayName,Status,StartType | ConvertTo-Json -Compress`).Output()
	if err != nil {
		return nil, fmt.Errorf("list services failed: %w", err)
	}

	var services []protocol.ServiceInfo
	if err := json.Unmarshal(out, &services); err != nil {
		var single protocol.ServiceInfo
		if err2 := json.Unmarshal(out, &single); err2 == nil {
			services = []protocol.ServiceInfo{single}
		} else {
			return nil, fmt.Errorf("parse failed: %w", err)
		}
	}

	return services, nil
}

// controlService start/stop/restart a Windows service
func controlService(name, action string) error {
	var err error
	switch action {
	case "start":
		_, err = exec.Command("powershell.exe", "-NoProfile", "-NonInteractive",
			fmt.Sprintf(`Start-Service -Name '%s'`, name)).CombinedOutput()
	case "stop":
		_, err = exec.Command("powershell.exe", "-NoProfile", "-NonInteractive",
			fmt.Sprintf(`Stop-Service -Name '%s' -Force`, name)).CombinedOutput()
	case "restart":
		_, err = exec.Command("powershell.exe", "-NoProfile", "-NonInteractive",
			fmt.Sprintf(`Restart-Service -Name '%s' -Force`, name)).CombinedOutput()
	default:
		return fmt.Errorf("unknown action: %s", action)
	}
	return err
}

// listProcesses returns running processes matching an optional filter
func listProcesses(filter string) ([]protocol.ProcessInfo, error) {
	var psScript string
	if filter != "" {
		psScript = fmt.Sprintf(`Get-Process | Where-Object { $_.Name -like '*%s*' } | Select-Object Id,ProcessName,CPU,WorkingSet64 | ConvertTo-Json -Compress`, filter)
	} else {
		psScript = `Get-Process | Select-Object Id,ProcessName,CPU,WorkingSet64 | ConvertTo-Json -Compress`
	}

	out, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", psScript).Output()
	if err != nil {
		return nil, fmt.Errorf("list processes failed: %w", err)
	}

	var procs []protocol.ProcessInfo
	if err := json.Unmarshal(out, &procs); err != nil {
		var single protocol.ProcessInfo
		if err2 := json.Unmarshal(out, &single); err2 == nil {
			procs = []protocol.ProcessInfo{single}
		} else {
			return nil, fmt.Errorf("parse failed: %w", err)
		}
	}

	// Convert WorkingSet64 from bytes to MB
	for i := range procs {
		procs[i].MemMB = float64(procs[i].MemMB) / (1024 * 1024)
		procs[i].Command = ""
	}

	return procs, nil
}

// sysInfo holds system information
type sysInfo struct {
	Hostname  string
	OS        string
	Uptime    int64
	MemTotal  uint64
	MemUsed   uint64
	DiskTotal uint64
	DiskUsed  uint64
}

// getSysInfo returns system information
func getSysInfo() (*sysInfo, error) {
	info := &sysInfo{}

	name, err := getHostnameFromSystem()
	if err != nil {
		return nil, fmt.Errorf("get hostname failed: %w", err)
	}
	info.Hostname = name

	out, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive",
		`(Get-CimInstance Win32_OperatingSystem).Caption`).Output()
	if err == nil {
		info.OS = strings.TrimSpace(string(out))
	} else {
		info.OS = "Windows"
	}

	memOut, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive",
		`(Get-CimInstance Win32_OperatingSystem) | Select-Object TotalVisibleMemorySize,FreePhysicalMemory | ConvertTo-Json -Compress`).Output()
	if err == nil {
		var mem struct {
			TotalVisibleMemorySize uint64 `json:"TotalVisibleMemorySize"`
			FreePhysicalMemory     uint64 `json:"FreePhysicalMemory"`
		}
		if json.Unmarshal(memOut, &mem) == nil {
			info.MemTotal = mem.TotalVisibleMemorySize / 1024
			info.MemUsed = (mem.TotalVisibleMemorySize - mem.FreePhysicalMemory) / 1024
		}
	}

	diskOut, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive",
		`(Get-CimInstance Win32_LogicalDisk -Filter "DeviceID='C:'") | Select-Object Size,FreeSpace | ConvertTo-Json -Compress`).Output()
	if err == nil {
		var disk struct {
			Size      uint64 `json:"Size"`
			FreeSpace uint64 `json:"FreeSpace"`
		}
		if json.Unmarshal(diskOut, &disk) == nil {
			info.DiskTotal = disk.Size / (1024 * 1024 * 1024)
			info.DiskUsed = (disk.Size - disk.FreeSpace) / (1024 * 1024 * 1024)
		}
	}

	upOut, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive",
		`(Get-Date) - (Get-CimInstance Win32_OperatingSystem).LastBootUpTime | Select-Object TotalSeconds | ConvertTo-Json -Compress`).Output()
	if err == nil {
		var up struct {
			TotalSeconds float64 `json:"TotalSeconds"`
		}
		if json.Unmarshal(upOut, &up) == nil {
			info.Uptime = int64(up.TotalSeconds)
		}
	}

	return info, nil
}

// updateConfigTarget updates the target agent in the config file
func updateConfigTarget(newAgent string) error {
	cfgPath := getConfigPath()

	type agentConfig struct {
		MachineID    string `yaml:"machine_id"`
		MachineToken string `yaml:"machine_token"`
		TargetAgent  string `yaml:"target_agent"`
		GatewayURL   string `yaml:"gateway_url"`
	}

	cfg := agentConfig{
		TargetAgent:  newAgent,
		GatewayURL:   config.GatewayURL,
		MachineToken: config.MachineToken,
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal config failed: %w", err)
	}

	// Ensure directory exists
	dir := filepath.Dir(cfgPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("mkdir failed: %w", err)
	}

	return os.WriteFile(cfgPath, data, 0644)
}

func getConfigPath() string {
	return filepath.Join(os.Getenv("PROGRAMDATA"), "HermesWindowsAgent", "agent.yaml")
}