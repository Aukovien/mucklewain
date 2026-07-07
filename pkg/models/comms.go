package models

// checkin metadata sent by the agent
type CheckIn struct {
	AgentID  string `json:"agent_id"`
	Hostname string `json:"hostname"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	User     string `json:"user"`
	PID      int    `json:"pid"`
}

// task queued for execution
type Task struct {
	TaskID    string   `json:"task_id"`
	Command   string   `json:"command"`
	Arguments []string `json:"arguments"`
}

// result payload from a completed task
type Result struct {
	TaskID string `json:"task_id"`
	Output string `json:"output"`
	Error  string `json:"error,omitempty"`
}
