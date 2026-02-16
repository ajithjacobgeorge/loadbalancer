package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

type Instance struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	LastSeen  time.Time `json:"last_seen"`
	PID       int       `json:"pid"`
}

type Registry struct {
	sync.RWMutex
	instances map[string]*Instance
	nextPort  int
}

func (r *Registry) Register(inst Instance) {
	r.Lock()
	defer r.Unlock()
	
	// If it's an external registration (manual node), setup default LastSeen
	if inst.LastSeen.IsZero() {
		inst.LastSeen = time.Now()
	}
	
	// Keep existing PID if re-registering
	if existing, ok := r.instances[inst.ID]; ok && inst.PID == 0 {
		inst.PID = existing.PID
	}

	r.instances[inst.ID] = &inst
	log.Printf("Heartbeat from instance: %s at %s\n", inst.ID, inst.URL)
}

func (r *Registry) Provision(serverId string) error {
	r.Lock()
	port := r.nextPort
	r.nextPort++
	r.Unlock()

	// Get path to server.js
	absPath := os.Getenv("NODE_SERVER_PATH")
	if absPath == "" {
		absPath, _ = filepath.Abs("../test-servers/server.js")
	}
	cmd := exec.Command("node", absPath)
	cmd.Env = append(os.Environ(), 
		fmt.Sprintf("PORT=%d", port),
		fmt.Sprintf("SERVER_ID=%s", serverId),
	)

	// Redirect output or it might block
	// For now, we'll just let it run in background
	if err := cmd.Start(); err != nil {
		return err
	}

	log.Printf("Provisioned new instance %s on port %d (PID: %d)\n", serverId, port, cmd.Process.Pid)

	// We don't register it here, the node will register itself via /register
	// but we track the PID separately for management
	r.Lock()
	r.instances[serverId] = &Instance{
		ID:       serverId,
		URL:      fmt.Sprintf("http://localhost:%d", port),
		PID:      cmd.Process.Pid,
		LastSeen: time.Now(),
	}
	r.Unlock()

	return nil
}

func (r *Registry) Terminate(id string) error {
	r.Lock()
	inst, ok := r.instances[id]
	if !ok {
		r.Unlock()
		return fmt.Errorf("instance not found")
	}
	pid := inst.PID
	delete(r.instances, id)
	r.Unlock()

	if pid == 0 {
		return fmt.Errorf("instance %s has no associated PID (manual node?)", id)
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		return err
	}

	log.Printf("Terminating instance %s (PID: %d)\n", id, pid)
	return proc.Kill()
}

func (r *Registry) GetHealthy() []string {
	r.RLock()
	defer r.RUnlock()
	var healthy []string
	now := time.Now()
	for _, inst := range r.instances {
		// Consider healthy if seen in last 30 seconds
		if now.Sub(inst.LastSeen) < 30*time.Second {
			healthy = append(healthy, inst.URL)
		}
	}
	return healthy
}

func (r *Registry) Cleanup() {
	for {
		time.Sleep(10 * time.Second)
		r.Lock()
		now := time.Now()
		for id, inst := range r.instances {
			if now.Sub(inst.LastSeen) > 60*time.Second {
				log.Printf("Removing stale instance: %s\n", id)
				delete(r.instances, id)
			}
		}
		r.Unlock()
	}
}

var registry = Registry{
	instances: make(map[string]*Instance),
	nextPort:  9000,
}

func main() {
	http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var inst Instance
		if err := json.NewDecoder(r.Body).Decode(&inst); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		registry.Register(inst)
		w.WriteHeader(http.StatusOK)
	})

	http.HandleFunc("/provision", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		id := fmt.Sprintf("cloud-node-%d", time.Now().UnixNano()%10000)
		if err := registry.Provision(id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, "Provisioned %s", id)
	})

	http.HandleFunc("/instances", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		
		if r.Method == http.MethodDelete {
			if id == "" {
				http.Error(w, "ID required", http.StatusBadRequest)
				return
			}
			if err := registry.Terminate(id); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusOK)
			return
		}

		if r.Method == http.MethodGet {
			if id == "" {
				registry.RLock()
				defer registry.RUnlock()
				list := []*Instance{}
				for _, inst := range registry.instances {
					list = append(list, inst)
				}
				json.NewEncoder(w).Encode(list)
				return
			}
			// Get single
			registry.RLock()
			inst, ok := registry.instances[id]
			registry.RUnlock()
			if !ok {
				http.Error(w, "Not found", http.StatusNotFound)
				return
			}
			json.NewEncoder(w).Encode(inst)
		}
	})

	http.HandleFunc("/backends", func(w http.ResponseWriter, r *http.Request) {
		backends := registry.GetHealthy()
		json.NewEncoder(w).Encode(backends)
	})

	go registry.Cleanup()

	port := 8888
	log.Printf("Cloud Control Plane started at :%d\n", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), nil); err != nil {
		log.Fatal(err)
	}
}
