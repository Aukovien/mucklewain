package core

import (
	"fmt"
	"sync"
	"time"

	"mucklewain/pkg/models"
)

type Agent struct {
	Info      models.CheckIn
	LastSeen  time.Time
	TaskQueue chan models.Task
}

type AgentManager struct {
	mu     sync.RWMutex
	agents map[string]*Agent
}

func NewAgentManager() *AgentManager {
	return &AgentManager{
		agents: make(map[string]*Agent),
	}
}

// register safely adds or updates an agent state
func (am *AgentManager) Register(info models.CheckIn) {
	am.mu.Lock()
	defer am.mu.Unlock()

	if _, exists := am.agents[info.AgentID]; !exists {
		am.agents[info.AgentID] = &Agent{
			Info:      info,
			LastSeen:  time.Now(),
			TaskQueue: make(chan models.Task, 100), // cap at 100 queued tasks
		}
	} else {
		am.agents[info.AgentID].LastSeen = time.Now()
	}
}

// gettasks drains all pending tasks for a given agent
func (am *AgentManager) GetTasks(agentID string) []models.Task {
	am.mu.RLock()
	agent, exists := am.agents[agentID]
	am.mu.RUnlock()

	if !exists {
		return nil
	}

	var pending []models.Task

	// drain the channel
	for {
		select {
		case task := <-agent.TaskQueue:
			pending = append(pending, task)
		default:
			return pending
		}
	}
}

// queuetask pushes a new task to the agent buffer
func (am *AgentManager) QueueTask(agentID string, task models.Task) error {
	// rlock is fine here, just grabbing the pointer
	am.mu.RLock()
	agent, exists := am.agents[agentID]
	am.mu.RUnlock()

	if !exists {
		return fmt.Errorf("agent %s not found", agentID)
	}

	// non-blocking send to prevent hanging if queue fills
	select {
	case agent.TaskQueue <- task:
		return nil
	default:
		return fmt.Errorf("task queue full for agent %s", agentID)
	}
}
