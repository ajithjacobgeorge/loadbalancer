# Cloud Simulator ☁️

A lightweight, containerized "Infrastructure-in-a-Box" simulation built with **Go** and **Node.js**. This project simulates a cloud environment featuring a self-healing control plane, a dynamic load balancer, and elastic compute nodes.

## 🏗️ Architecture

The system consists of three main architectural components:

1.  **Control Plane (Orchestrator)**: The brain of the cloud. It manages the registry of healthy instances and can dynamically provision or terminate Node.js "virtual nodes" as child processes.
2.  **Dynamic Load Balancer**: A cloud-native reverse proxy that polls the Control Plane for healthy backends, distributing traffic via a Round Robin algorithm without requiring restarts.
3.  **Compute Nodes**: Simple Node.js HTTP servers that automatically register with the Control Plane upon startup and maintain heartbeats.

## 🚀 Getting Started

### Prerequisites
- **Docker & Docker Compose** (Recommended)
- **Go 1.24+** (For local builds)
- **Node.js 24+** (For local node execution)

### Option 1: Quick Start with Docker (Recommended)
Launch the entire infrastructure with a single command:
```bash
docker-compose up -d
```
This starts the Control Plane (port 8888) and the Load Balancer (port 8080) in an isolated network.

### Option 2: Native Execution
1.  **Start Control Plane**:
    ```bash
    cd control-plane && go run main.go
    ```
2.  **Start Load Balancer**:
    ```bash
    cd load-balancer && go run main.go -cp http://localhost:8888
    ```

## 🛠️ Using the Cloud CLI

The `cloud-cli` is your interface for managing the simulated infrastructure.

### Build the CLI
```bash
cd cli && go build -o cloud-cli main.go
```

### Commands
- **Check Status**: `./cloud-cli status`
- **List Nodes**: `./cloud-cli ls`
- **Scale Up**: `./cloud-cli up 3` (Provision 3 new nodes)
- **Scale Down**: `./cloud-cli down <node-id>` (Terminate a specific node)

## 📂 Project Structure
- `/control-plane`: Go orchestrator and instance registry.
- `/load-balancer`: Go reverse proxy with dynamic discovery.
- `/test-servers`: Node.js backend server template.
- `/cli`: Go command-line tool for cloud management.
- `docker-compose.yml`: Infrastructure orchestration.

## 🐧 Ubuntu Deployment
For moving this to an Ubuntu server, please refer to the [Deployment Guide](DEPLOYMENT.md).

## 🛡️ License
MIT
