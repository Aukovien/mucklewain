package listener

import (
	"encoding/json"
	"fmt"
	"net/http"

	"mucklewain/pkg/core"
	"mucklewain/pkg/models"
)

type HTTPListener struct {
	Port    int
	Manager *core.AgentManager
}

func (h *HTTPListener) Start() error {
	mux := http.NewServeMux()

	// agent endpoints
	mux.HandleFunc("/api/v1/beacon", h.handleBeacon)
	mux.HandleFunc("/api/v1/result", h.handleResult)

	addr := fmt.Sprintf(":%d", h.Port)
	fmt.Printf("[*] starting http listener on %s\n", addr)

	return http.ListenAndServe(addr, mux)
}

func (h *HTTPListener) handleBeacon(w http.ResponseWriter, r *http.Request) {
	var checkIn models.CheckIn
	if err := json.NewDecoder(r.Body).Decode(&checkIn); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// register agent and fetch pending tasks
	h.Manager.Register(checkIn)
	tasks := h.Manager.GetTasks(checkIn.AgentID)

	// ship tasks back to agent
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func (h *HTTPListener) handleResult(w http.ResponseWriter, r *http.Request) {
	var result models.Result
	if err := json.NewDecoder(r.Body).Decode(&result); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// todo: route this to operator console instead of stdout
	fmt.Printf("[+] task %s completed:\n%s\n", result.TaskID, result.Output)
	w.WriteHeader(http.StatusOK)
}
