package agent

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"os/exec"
	"time"

	"hermes-windows-agent/internal/config"
	"hermes-windows-agent/internal/protocol"
)

// handleExecute runs a PowerShell command
func (a *Agent) handleExecute(cmd protocol.ExecuteCmd) error {
	log.Printf("execute: %s (timeout=%d)", cmd.Command, cmd.Timeout)

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cmd.Timeout)*time.Second)
	defer cancel()

	var result protocol.ResponseMsg
	result.Type = "response"
	result.RequestID = cmd.RequestID
	result.DurationMs = 0

	start := time.Now()
	err := a.runPowerShell(ctx, cmd.Command, &result.Output, &result.Error)
	result.DurationMs = time.Since(start).Milliseconds()

	if err != nil {
		log.Printf("execute error: %v", err)
	}

	return a.sendJSON(result)
}

func (a *Agent) runPowerShell(ctx context.Context, command string, output, errOut *string) error {
	cmd := exec.CommandContext(ctx, "powershell.exe",
		"-NoProfile",
		"-NonInteractive",
		"-ExecutionPolicy", "Bypass",
		"-Command", command,
	)

	out, err := cmd.CombinedOutput()
	*output = string(out)
	if err != nil {
		*errOut = err.Error()
	}
	return nil
}

// handleFileCopy handles file push/pull
func (a *Agent) handleFileCopy(cmd protocol.FileCopyCmd) error {
	log.Printf("file_copy: action=%s source=%s dest=%s", cmd.Action, cmd.Source, cmd.Dest)

	var result protocol.FileResponseMsg
	result.Type = "file_response"
	result.RequestID = cmd.RequestID

	switch cmd.Action {
	case "put":
		data, err := base64.StdEncoding.DecodeString(cmd.Data)
		if err != nil {
			result.Error = fmt.Sprintf("base64 decode failed: %v", err)
			return a.sendJSON(result)
		}
		if err := writeFile(cmd.Dest, data); err != nil {
			result.Error = fmt.Sprintf("write file failed: %v", err)
			return a.sendJSON(result)
		}
		result.Data = "ok"

	case "get":
		data, err := readFile(cmd.Source)
		if err != nil {
			result.Error = fmt.Sprintf("read file failed: %v", err)
			return a.sendJSON(result)
		}
		result.Data = base64.StdEncoding.EncodeToString(data)

	default:
		result.Error = fmt.Sprintf("unknown action: %s", cmd.Action)
	}

	return a.sendJSON(result)
}

// handleServiceControl manages Windows services
func (a *Agent) handleServiceControl(cmd protocol.ServiceControlCmd) error {
	log.Printf("service_control: service=%s action=%s", cmd.Service, cmd.Action)

	var result protocol.ServiceListResponseMsg
	result.Type = "service_list_response"
	result.RequestID = cmd.RequestID

	switch cmd.Action {
	case "list":
		services, err := listServices()
		if err != nil {
			result.Error = err.Error()
		} else {
			result.Services = services
		}

	case "start", "stop", "restart":
		err := controlService(cmd.Service, cmd.Action)
		if err != nil {
			result.Error = err.Error()
		}
		result.Services = []protocol.ServiceInfo{}

	default:
		result.Error = fmt.Sprintf("unknown action: %s", cmd.Action)
	}

	return a.sendJSON(result)
}

// handleProcessList enumerates running processes
func (a *Agent) handleProcessList(cmd protocol.ProcessListCmd) error {
	log.Printf("process_list: filter=%s", cmd.Filter)

	var result protocol.ProcessListResponseMsg
	result.Type = "process_list_response"
	result.RequestID = cmd.RequestID

	procs, err := listProcesses(cmd.Filter)
	if err != nil {
		result.Error = err.Error()
	} else {
		result.Processes = procs
	}

	return a.sendJSON(result)
}

// handleSysInfo returns system information
func (a *Agent) handleSysInfo(cmd protocol.SysInfoCmd) error {
	log.Printf("sysinfo")

	var result protocol.SysInfoResponseMsg
	result.Type = "sysinfo_response"
	result.RequestID = cmd.RequestID

	info, err := getSysInfo()
	if err != nil {
		result.Error = err.Error()
	} else {
		result.Hostname = info.Hostname
		result.OS = info.OS
		result.Arch = "amd64"
		result.Uptime = info.Uptime
		result.MemTotal = info.MemTotal
		result.MemUsed = info.MemUsed
		result.DiskTotal = info.DiskTotal
		result.DiskUsed = info.DiskUsed
	}

	return a.sendJSON(result)
}

// handleReassign switches the agent's target
func (a *Agent) handleReassign(cmd protocol.ReassignCmd) error {
	log.Printf("reassign: new_agent=%s", cmd.NewAgent)

	var result protocol.ReassignResponseMsg
	result.Type = "reassign_response"
	result.RequestID = cmd.RequestID
	result.NewAgent = cmd.NewAgent

	if err := updateConfigTarget(cmd.NewAgent); err != nil {
		result.Success = false
		result.Error = err.Error()
	} else {
		result.Success = true
		config.AgentID = cmd.NewAgent
	}

	return a.sendJSON(result)
}

// Type alias routers for JSON unmarshaling
type ExecuteCmd protocol.ExecuteCmd
type FileCopyCmd protocol.FileCopyCmd
type ServiceControlCmd protocol.ServiceControlCmd
type ProcessListCmd protocol.ProcessListCmd
type SysInfoCmd protocol.SysInfoCmd
type ReassignCmd protocol.ReassignCmd