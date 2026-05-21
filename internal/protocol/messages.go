package protocol

// Message types for agent <-> gateway communication

// Inbound: gateway -> agent
type ExecuteCmd struct {
	Type      string `json:"type"`       // "execute"
	RequestID string `json:"request_id"`
	Command   string `json:"command"`    // PowerShell command string
	Timeout   int    `json:"timeout"`    // seconds
}

type FileCopyCmd struct {
	Type      string `json:"type"`     // "file_copy"
	RequestID string `json:"request_id"`
	Action    string `json:"action"`   // "put" or "get"
	Source    string `json:"source"`   // remote source path
	Dest      string `json:"dest"`     // local dest path
	Data      string `json:"data"`      // base64 encoded file content (for put)
}

type ServiceControlCmd struct {
	Type      string `json:"type"`     // "service_control"
	RequestID string `json:"request_id"`
	Service   string `json:"service"`  // service name
	Action    string `json:"action"`   // "list", "start", "stop", "restart"
}

type ProcessListCmd struct {
	Type      string `json:"type"`     // "process_list"
	RequestID string `json:"request_id"`
	Filter    string `json:"filter"`   // optional name filter
}

type SysInfoCmd struct {
	Type      string `json:"type"`     // "sysinfo"
	RequestID string `json:"request_id"`
}

type ReassignCmd struct {
	Type      string `json:"type"`     // "reassign"
	RequestID string `json:"request_id"`
	NewAgent  string `json:"new_agent"` // agent ID to reassign to
}

// Outbound: agent -> gateway
type RegisterMsg struct {
	Type         string   `json:"type"`
	MachineID    string   `json:"machine_id"`
	Hostname     string   `json:"hostname"`
	OSVersion    string   `json:"os_version"`
	MachineToken string   `json:"machine_token"`
	TargetAgent  string   `json:"target_agent"`
	Capabilities []string `json:"capabilities"`
}

type HeartbeatMsg struct {
	Type        string `json:"type"`
	MachineID   string `json:"machine_id"`
	Status      string `json:"status"`
	LastCommandMs int   `json:"last_command_ms"`
}

type ResponseMsg struct {
	Type       string `json:"type"`
	RequestID  string `json:"request_id"`
	Output     string `json:"output"`
	Error      string `json:"error"`
	DurationMs int64  `json:"duration_ms"`
}

type FileResponseMsg struct {
	Type      string `json:"type"`
	RequestID string `json:"request_id"`
	Data      string `json:"data"`
	Error     string `json:"error"`
}

type ServiceListResponseMsg struct {
	Type      string        `json:"type"`
	RequestID string        `json:"request_id"`
	Services  []ServiceInfo `json:"services"`
	Error     string        `json:"error"`
}

type ServiceInfo struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Status      string `json:"status"`
	StartType   string `json:"start_type"`
}

type ProcessListResponseMsg struct {
	Type      string        `json:"type"`
	RequestID string        `json:"request_id"`
	Processes []ProcessInfo `json:"processes"`
	Error     string        `json:"error"`
}

type ProcessInfo struct {
	PID     int     `json:"pid"`
	Name    string  `json:"name"`
	CPU     float64 `json:"cpu_percent"`
	MemMB   float64 `json:"mem_mb"`
	Command string  `json:"command"`
}

type SysInfoResponseMsg struct {
	Type        string `json:"type"`
	RequestID   string `json:"request_id"`
	Hostname    string `json:"hostname"`
	OS          string `json:"os"`
	Arch        string `json:"arch"`
	Uptime      int64  `json:"uptime_secs"`
	MemTotal    uint64 `json:"mem_total_mb"`
	MemUsed     uint64 `json:"mem_used_mb"`
	DiskTotal   uint64 `json:"disk_total_gb"`
	DiskUsed    uint64 `json:"disk_used_gb"`
	Error       string `json:"error"`
}

type ReassignResponseMsg struct {
	Type      string `json:"type"`
	RequestID string `json:"request_id"`
	Success   bool   `json:"success"`
	NewAgent  string `json:"new_agent"`
	Error     string `json:"error"`
}