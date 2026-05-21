# Hermes Windows Agent — SPEC

## Overview

A Go binary (`.exe`) that runs as a Windows background service. It initiates an outbound WebSocket connection to the Hermes gateway over Tailscale and registers itself as a remote Windows endpoint. All intelligence stays on the Hermes side (relay model).

```
Windows Machine (Tailscale network)
  └── hermes-windows-agent.exe
        └── Outbound WebSocket → http://100.124.99.45:8642
        └── Exposes: PowerShell, FileOps, Services, Processes

Karn/Bob (Hermes agents on Tailscale)
  └── Hermes Gateway (:8642 on Tailscale IP)
        └── Sees Windows agent as remote tool provider
        └── Routes commands to Windows endpoint through the tunnel
```

**Network:** Outbound only. Windows firewall never needs an inbound rule. Tailscale handles the mesh — no public IP exposure.

---

## Configuration (Baked at Build Time)

All config is compile-time via Go build ldflags:

| Flag | Description |
|------|-------------|
| `-ldflags "-X main.gatewayURL=..."` | Gateway WebSocket URL |
| `-ldflags "-X main.machineToken=..."` | Pre-generated machine token |
| `-ldflags "-X main.agentID=karn"` | Default target agent |

These become constants in `internal/config/config.go`.

---

## Core Capabilities

| Capability | Description |
|------------|-------------|
| **PowerShell Execution** | Run any PowerShell command, stream stdout/stderr back |
| **File Transfer** | Push files to Windows, pull files from Windows via SMB/WebSocket |
| **Service Manager** | List, start, stop, restart Windows services |
| **Process List** | Enumerate running processes with name/PID/cpu/mem |
| **System Info** | OS version, hostname, uptime, memory, disk |

---

## Connection Flow

```
1. Agent starts
2. Reads embedded config (gatewayURL, machineToken, agentID)
3. Initiates WebSocket to gatewayURL
4. Sends register message:
   {
     "type": "register",
     "machine_id": "<hostname>-<random>",
     "hostname": "<windows hostname>",
     "os_version": "<windows version>",
     "machine_token": "<token>",
     "target_agent": "karn",
     "capabilities": ["powershell","files","services","processes","sysinfo"]
   }
5. Gateway validates token against auth store
6. Agent enters heartbeat loop (every 30s)
7. Commands arrive over the WebSocket, agent executes locally, streams response
```

---

## Communication Protocol (JSON over WebSocket)

### Agent → Gateway

```json
{ "type": "register", "machine_id": "...", "hostname": "...", "os_version": "...", "machine_token": "...", "target_agent": "karn", "capabilities": [...] }
{ "type": "heartbeat", "machine_id": "...", "status": "alive", "last_command_ms": 0 }
{ "type": "response", "request_id": "...", "output": "...", "error": "", "duration_ms": 0 }
{ "type": "file_response", "request_id": "...", "data": "base64...", "error": "" }
```

### Gateway → Agent

```json
{ "type": "execute", "request_id": "...", "command": "Get-Process", "timeout": 60 }
{ "type": "file_copy", "request_id": "...", "action": "put|get", "source": "...", "dest": "C:\\...", "data": "base64..." }
{ "type": "service_control", "request_id": "...", "service": "...", "action": "list|start|stop|restart" }
{ "type": "process_list", "request_id": "...", "filter": "chrome" }
{ "type": "sysinfo", "request_id": "..." }
{ "type": "reassign", "request_id": "...", "new_agent": "bob" }
```

---

## Windows Service Integration

The agent runs as a Windows service. Management:

```powershell
hermes-agent.exe /install     # Install as service, start on boot
hermes-agent.exe /uninstall   # Remove service
hermes-agent.exe /run         # Run foreground (debug mode)
hermes-agent.exe /status      # Check service state
hermes-agent.exe /reconnect   # Drop tunnel and reconnect
```

On install, writes config to `%PROGRAMDATA%\HermesWindowsAgent\agent.yaml`:
```yaml
machine_id: DESKTOP-XXXXX-abc123
machine_token: prefilled-from-build
target_agent: karn
gateway_url: http://100.124.99.45:8642
```

---

## Security

- **Outbound only** — no inbound ports on Windows needed
- **Pre-baked machine token** — stored in config file, not hardcoded in binary
- **TLS** — gateway connection over HTTPS in production (gateway handles TLS termination)
- **Token-per-machine** — can't be reused across machines
- **Agent reassignment requires gateway auth** — can't be hijacked from outside

---

## File Structure

```
hermes-windows-agent/
├── main.go                          # Entrypoint, flag parsing, service entry
├── go.mod
├── go.sum
├── internal/
│   ├── agent/
│   │   ├── agent.go                 # Main agent loop, WebSocket client
│   │   ├── register.go              # Register message construction
│   │   ├── heartbeat.go             # Heartbeat loop
│   │   ├── powershell.go            # Execute PowerShell commands
│   │   ├── files.go                 # File push/pull via WebSocket
│   │   ├── services.go              # Windows service management
│   │   ├── processes.go             # Process enumeration
│   │   └── sysinfo.go               # System information
│   ├── config/
│   │   └── config.go                # Build-time config (ldflags)
│   ├── service/
│   │   └── windows.go               # Windows service registration
│   └── protocol/
│       └── messages.go              # JSON message types
├── build/
│   └── build.sh                     # Build script with ldflags
├── SPEC.md
└── README.md
```

---

## Build

```bash
# Development (local build)
go build -ldflags "-X main.gatewayURL=http://localhost:8642 -X main.machineToken=dev-token -X main.agentID=karn" -o hermes-agent.exe

# Production (cross-compile for Windows from Linux)
GOOS=windows GOARCH=amd64 go build -ldflags "-X main.gatewayURL=http://100.124.99.45:8642 -X main.machineToken=$MACHINE_TOKEN -X main.agentID=karn" -o hermes-agent.exe
```

---

## Dependencies

- `github.com/gorilla/websocket` — WebSocket client
- `github.com/google/uuid` — machine_id generation
- `golang.org/x/sys/windows` — Windows service API, registry access
- `gopkg.in/yaml.v3` — agent.yaml config读写

No external runtime dependencies. Single static binary.

---

## Out of Scope (v1)

- TLS cert management on agent side (gateway handles TLS)
- Multiple simultaneous agent owners (one agent, one owner at a time)
- File browser / interactive shell (direct command execution only)
- Automatic updates