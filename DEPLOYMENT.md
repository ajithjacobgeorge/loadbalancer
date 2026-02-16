# Deployment Guide: Ubuntu Server

To move your Cloud Simulator to an Ubuntu server, the most efficient way is to transfer the source code and use Docker Compose. This ensures environment parity between your local machine and the server.

## 1. Files to Move
You should move the entire `cloudsimulator` project folder. Specifically, ensure these are present:
- `control-plane/` (Source + Dockerfile)
- `load-balancer/` (Source + Dockerfile)
- `test-servers/` (Node.js source)
- `cli/` (CLI source)
- `docker-compose.yml`

### How to Transfer
You can use `scp` or `rsync` from your local terminal:
```bash
scp -r /path/to/cloudsimulator user@your-ubuntu-ip:~/
```

## 2. Server Prerequisites
On your Ubuntu server, ensure the following are installed:
1. **Docker**: `sudo apt update && sudo apt install docker.io -y`
2. **Docker Compose**: `sudo apt install docker-compose-v2 -y`
3. **Go 1.24+ (Optional)**: If you want to build the `cloud-cli` directly on the server.

## 3. Launching the Infrastructure
Once the files are on the server:
```bash
cd ~/cloudsimulator
docker compose up -d
```

## 4. Using the CLI on Ubuntu
You need a Linux version of the CLI. You can build it on the server:
```bash
cd ~/cloudsimulator/cli
go build -o cloud-cli main.go
./cloud-cli status
```

## 5. Remote Access
If you want to access the Load Balancer from outside the Ubuntu server:
- Ensure port **8080** (LB) is open in your server's firewall (e.g., `ufw allow 8080`).
- If you want to use the CLI from your *local* machine but talk to the *server*:
    - Edit `cli/main.go` locally to change `cpUrl` to `http://your-ubuntu-ip:8888`.
    - Open port **8888** on the server firewall.
