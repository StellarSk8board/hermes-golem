# Testing the Hermes Windows Agent

## Prerequisites

- Windows 10/11 machine on the same network as the Hermes gateway
- Tailscale installed and connected (for production deployment)
- PowerShell 5.1+

## Build the Agent

On the **Linux build machine**:

```bash
cd ~/projects/hermes-windows-agent

# For dev (localhost gateway)
go build -ldflags "-X main.gatewayURL=http://localhost:8642 -X main.machineToken=dev-token -X main.agentID=karn" -o hermes-agent.exe .

# For production (Tailscale IP of gateway)
GOOS=windows GOARCH=amd64 go build \
  -ldflags "-X main.gatewayURL=http://100.124.99.45:8642 -X main.machineToken=<MACHINE_TOKEN> -X main.agentID=karn" \
  -o hermes-agent.exe .
```

The binary is at `hermes-agent.exe` (8.6 MB).

## Transfer to Windows

Copy `hermes-agent.exe` to the Windows machine. Use a USB drive, SMB share, or:

```powershell
# From Linux to Windows via SMB (if credentials known)
curl -T hermes-agent.exe smb://windows-host/c$/temp/hermes-agent.exe
```

## Run the Gateway (Linux)

On the **Linux machine running Hermes**:

```bash
cd ~/projects/hermes-windows-gateway

# Dev mode (accepts any token)
./hermes-windows-gateway -listen 0.0.0.0:8642 &

# Verify
curl http://localhost:8642/health
# → {"status":"ok"}
```

## Test in Dev Mode

### Foreground (debug mode) — recommended for first test

```powershell
# On Windows — run in PowerShell
.\hermes-agent.exe /run
```

Expected output:
```
Hermes Windows Agent
  Gateway: http://localhost:8642
  AgentID: karn
  Token: dev-tok...
2026/05/21 17:00:00 Hermes Windows Agent starting...
2026/05/21 17:00:00   Gateway: http://localhost:8642
2026/05/21 17:00:00   TargetAgent: karn
2026/05/21 17:00:00   MachineID: WINDOWS-PC-abc12345
2026/05/21 17:00:00 Connected to gateway
2026/05/21 17:00:00 Registering as machine_id=WINDOWS-PC-abc12345 target_agent=karn
2026/05/21 17:00:00 Machine registered successfully
```

On Linux side, verify:
```bash
curl http://localhost:8642/machines
# → {"machines":[{"machine_id":"WINDOWS-PC-abc12345","hostname":"WINDOWS-PC",...}]}
```

### Install as Windows Service (optional)

```powershell
# Run PowerShell as Administrator
.\hermes-agent.exe /install

# Check status
.\hermes-agent.exe /status

# View service
sc query HermesWindowsAgent
```

### Test Capabilities

Once registered, test each capability by sending commands via the gateway REST API:

```bash
# Execute a PowerShell command
curl -X POST http://localhost:8642/command \
  -H "Content-Type: application/json" \
  -d '{
    "machine_id": "WINDOWS-PC-abc12345",
    "command": {
      "type": "execute",
      "request_id": "test-1",
      "command": "Get-Process | Select-Object -First 3 Name,Id | ConvertTo-Json",
      "timeout": 30
    }
  }'

# Get system info
curl -X POST http://localhost:8642/command \
  -H "Content-Type: application/json" \
  -d '{
    "machine_id": "WINDOWS-PC-abc12345",
    "command": {
      "type": "sysinfo",
      "request_id": "test-2"
    }
  }'

# List services
curl -X POST http://localhost:8642/command \
  -H "Content-Type: application/json" \
  -d '{
    "machine_id": "WINDOWS-PC-abc12345",
    "command": {
      "type": "service_control",
      "request_id": "test-3",
      "service": "",
      "action": "list"
    }
  }'

# Push a file to Windows
curl -X POST http://localhost:8642/command \
  -H "Content-Type: application/json" \
  -d '{
    "machine_id": "WINDOWS-PC-abc12345",
    "command": {
      "type": "file_copy",
      "request_id": "test-4",
      "action": "put",
      "dest": "C:\\temp\\test.txt",
      "data": "'$(echo -n 'hello from windows agent' | base64)'"
    }
  }'
```

### Expected Responses

Each command returns a JSON response on the WebSocket connection from the agent. The `/command` endpoint returns `{"status":"sent"}` on success, or an error. The actual command result comes back over the WebSocket.

To capture responses, either:
1. Run Karn with debug output enabled
2. Or use a WebSocket client connected to the gateway's internal event hook

## Troubleshooting

### "connection refused" on Windows
- Gateway not running on Linux → start it with `./hermes-windows-gateway -listen 0.0.0.0:8642`
- Firewall blocking port 8642 → `sudo ufw allow 8642`

### "invalid token" in gateway logs
- Dev mode: tokens should work without auth file
- Prod mode: check the token in the auth JSON matches exactly

### Agent starts but immediately disconnects
- Check the gateway logs for why registration failed
- Try with `/run` flag to see detailed output

### Service fails to start
- Run in foreground first: `hermes-agent.exe /run`
- Check Windows Event Viewer → Application log
- Ensure no other process is holding the WebSocket port