package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"text/tabwriter"
	"time"
)

type Instance struct {
	ID       string    `json:"id"`
	URL      string    `json:"url"`
	LastSeen time.Time `json:"last_seen"`
	PID      int       `json:"pid"`
}

const cpUrl = "http://localhost:8888"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	command := os.Args[1]

	switch command {
	case "ls":
		listInstances()
	case "up":
		if len(os.Args) < 3 {
			provision(1)
		} else {
			var count int
			fmt.Sscanf(os.Args[2], "%d", &count)
			provision(count)
		}
	case "down":
		if len(os.Args) < 3 {
			fmt.Println("Usage: cloud-cli down <id>")
			return
		}
		terminate(os.Args[2])
	case "status":
		showStatus()
	default:
		printUsage()
	}
}

func printUsage() {
	fmt.Println("Cloud Simulator CLI")
	fmt.Println("Usage:")
	fmt.Println("  ls           List all active instances")
	fmt.Println("  up [count]   Provision new instances (default 1)")
	fmt.Println("  down <id>    Terminate a specific instance")
	fmt.Println("  status       Show cloud health summary")
}

func listInstances() {
	resp, err := http.Get(cpUrl + "/instances")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	var instances []Instance
	if err := json.NewDecoder(resp.Body).Decode(&instances); err != nil {
		log.Fatal(err)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "ID\tURL\tPID\tLAST SEEN")
	for _, inst := range instances {
		fmt.Fprintf(w, "%s\t%s\t%d\t%s\n", inst.ID, inst.URL, inst.PID, inst.LastSeen.Format("15:04:05"))
	}
	w.Flush()
}

func provision(count int) {
	for i := 0; i < count; i++ {
		resp, err := http.Post(cpUrl+"/provision", "application/json", nil)
		if err != nil {
			fmt.Printf("Error provisioning: %v\n", err)
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("Success: %s\n", string(body))
		resp.Body.Close()
	}
}

func terminate(id string) {
	client := &http.Client{}
	req, _ := http.NewRequest(http.MethodDelete, cpUrl+"/instances?id="+id, nil)
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		fmt.Printf("Instance %s terminated\n", id)
	} else {
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("Failed to terminate %s: %s\n", id, string(body))
	}
}

func showStatus() {
	resp, err := http.Get(cpUrl + "/instances")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	var instances []Instance
	json.NewDecoder(resp.Body).Decode(&instances)

	fmt.Println("--- Cloud Health Summary ---")
	fmt.Printf("Total Healthy Nodes: %d\n", len(instances))
	
	// Check Load Balancer
	lbResp, err := http.Get("http://localhost:8080")
	if err != nil {
		fmt.Println("Load Balancer: UNREACHABLE (port 8080)")
	} else {
		fmt.Println("Load Balancer: RUNNING (port 8080)")
		lbResp.Body.Close()
	}
}
