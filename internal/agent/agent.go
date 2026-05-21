package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"sync"
	"time"

	"hermes-windows-agent/internal/config"
	"hermes-windows-agent/internal/protocol"

	"github.com/gorilla/websocket"
	"github.com/google/uuid"
)

var dialer = websocket.Dialer{
	ReadBufferSize:  1024 * 64,
	WriteBufferSize: 1024 * 64,
}

// Agent is the main agent loop
type Agent struct {
	conn       *websocket.Conn
	machineID  string
	configPath string
	mu         sync.Mutex
	running    bool
}

// New creates a new agent
func New() *Agent {
	return &Agent{
		machineID: fmt.Sprintf("%s-%s", getHostname(), generateShortID()),
	}
}

// Run starts the agent loop
func (a *Agent) Run(ctx context.Context) error {
	a.mu.Lock()
	a.running = true
	a.mu.Unlock()

	log.Println("Hermes Windows Agent starting...")
	log.Printf("  Gateway: %s", config.GatewayURL)
	log.Printf("  TargetAgent: %s", config.AgentID)
	log.Printf("  MachineID: %s", a.machineID)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			if err := a.connectAndRun(ctx); err != nil {
				log.Printf("Connection error: %v. Reconnecting in 10s...", err)
				time.Sleep(10 * time.Second)
			}
		}
	}
}

func (a *Agent) connectAndRun(ctx context.Context) error {
	headers := http.Header{}
	headers.Set("X-Agent-ID", config.AgentID)
	headers.Set("X-Machine-ID", a.machineID)

	conn, _, err := dialer.Dial(config.GatewayURL, headers)
	if err != nil {
		return fmt.Errorf("dial failed: %w", err)
	}
	defer conn.Close()
	a.conn = conn
	log.Println("Connected to gateway")

	// Register
	if err := a.sendRegister(); err != nil {
		return fmt.Errorf("register failed: %w", err)
	}

	// Heartbeat
	go a.heartbeatLoop(ctx)

	// Read incoming commands
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			return fmt.Errorf("read failed: %w", err)
		}
		if err := a.handleMessage(message); err != nil {
			log.Printf("handle error: %v", err)
		}
	}
}

func (a *Agent) sendRegister() error {
	msg := protocol.RegisterMsg{
		Type:         "register",
		MachineID:    a.machineID,
		Hostname:     getHostname(),
		OSVersion:    getOSVersion(),
		MachineToken: config.MachineToken,
		TargetAgent:  config.AgentID,
		Capabilities: []string{"powershell", "files", "services", "processes", "sysinfo"},
	}
	log.Printf("Registering as machine_id=%s target_agent=%s", a.machineID, config.AgentID)
	return a.sendJSON(msg)
}

func (a *Agent) heartbeatLoop(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			msg := protocol.HeartbeatMsg{
				Type:      "heartbeat",
				MachineID: a.machineID,
				Status:    "alive",
			}
			if err := a.sendJSON(msg); err != nil {
				log.Printf("heartbeat failed: %v", err)
				return
			}
		}
	}
}

func (a *Agent) handleMessage(message []byte) error {
	var base struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(message, &base); err != nil {
		return fmt.Errorf("unmarshal base: %w", err)
	}

	switch base.Type {
	case "execute":
		var cmd protocol.ExecuteCmd
		if err := json.Unmarshal(message, &cmd); err != nil {
			return fmt.Errorf("unmarshal execute: %w", err)
		}
		return a.handleExecute(cmd)

	case "file_copy":
		var cmd protocol.FileCopyCmd
		if err := json.Unmarshal(message, &cmd); err != nil {
			return fmt.Errorf("unmarshal file_copy: %w", err)
		}
		return a.handleFileCopy(cmd)

	case "service_control":
		var cmd protocol.ServiceControlCmd
		if err := json.Unmarshal(message, &cmd); err != nil {
			return fmt.Errorf("unmarshal service_control: %w", err)
		}
		return a.handleServiceControl(cmd)

	case "process_list":
		var cmd protocol.ProcessListCmd
		if err := json.Unmarshal(message, &cmd); err != nil {
			return fmt.Errorf("unmarshal process_list: %w", err)
		}
		return a.handleProcessList(cmd)

	case "sysinfo":
		var cmd protocol.SysInfoCmd
		if err := json.Unmarshal(message, &cmd); err != nil {
			return fmt.Errorf("unmarshal sysinfo: %w", err)
		}
		return a.handleSysInfo(cmd)

	case "reassign":
		var cmd protocol.ReassignCmd
		if err := json.Unmarshal(message, &cmd); err != nil {
			return fmt.Errorf("unmarshal reassign: %w", err)
		}
		return a.handleReassign(cmd)

	default:
		return fmt.Errorf("unknown message type: %s", base.Type)
	}
}

func (a *Agent) sendJSON(v interface{}) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.conn == nil {
		return fmt.Errorf("not connected")
	}
	return a.conn.WriteJSON(v)
}

func generateShortID() string {
	id := uuid.New().String()
	return id[:8]
}

func getHostname() string {
	name, err := getHostnameFromSystem()
	if err != nil {
		return "windows-unknown"
	}
	return name
}

func getOSVersion() string {
	return runtime.GOOS + "/" + runtime.GOARCH
}