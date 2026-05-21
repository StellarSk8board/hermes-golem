package config

// Build-time configuration set via ldflags:
// go build -ldflags "-X main.gatewayURL=... -X main.machineToken=... -X main.agentID=..."

var (
	// GatewayURL is the WebSocket URL of the Hermes gateway
	GatewayURL = "http://localhost:8642"

	// MachineToken is the pre-generated unique token for this machine
	MachineToken = "dev-token"

	// AgentID is the default Hermes agent to attach to (karn, bob, etc.)
	AgentID = "karn"
)

// Config holds the runtime configuration loaded from agent.yaml
type Config struct {
	MachineID    string `yaml:"machine_id"`
	MachineToken string `yaml:"machine_token"`
	TargetAgent  string `yaml:"target_agent"`
	GatewayURL   string `yaml:"gateway_url"`
}