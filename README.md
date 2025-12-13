# Go-LoadBalancer

![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)
![Docker](https://img.shields.io/badge/Docker-Enabled-2496ED?style=flat&logo=docker)
![License](https://img.shields.io/badge/License-MIT-green)

A high-performance, concurrency-safe HTTP Load Balancer built from scratch using Go.

This project demonstrates core distributed system concepts including **Round-Robin scheduling**, **Active Health Checks**, and **Fault Tolerance**, without relying on external frameworks.

## 🚀 Features

- **Round-Robin Scheduling:** Distributes incoming traffic evenly across a pool of healthy servers.
- **Active Health Checks:** Periodically pings backends (every 20s). Automatically removes dead servers from the rotation and re-adds them when they recover.
- **Concurrency Safe:** Uses `sync.RWMutex` and `sync/atomic` to handle concurrent requests and state updates safely without race conditions.
- **Dockerized:** Fully containerized setup with `docker-compose` for instant deployment.
- **Fault Tolerant:** Skips dead servers instantly during request handling.

## 🛠️ Architecture

```mermaid
graph TD
    Client[Client Request] -->|HTTP| LB[Go Load Balancer :8000]
    LB -->|Round Robin| S1[Backend 1]
    LB -->|Round Robin| S2[Backend 2]
    LB -->|Round Robin| S3[Backend 3]

    subgraph "Docker Network"
    LB
    S1
    S2
    S3
    end
```

💻 Tech Stack
Language: Go (Golang)

Standard Libs: net/http, net/http/httputil, sync, sync/atomic

Infrastructure: Docker, Docker Compose

🏃‍♂️ Quick Start (Docker)
The easiest way to run the system is with Docker Compose. This spins up the Load Balancer and 3 mock backend servers.

Clone the repository

Bash

git clone [https://github.com/YOUR_USERNAME/go-loadbalancer.git](https://github.com/YOUR_USERNAME/go-loadbalancer.git)
cd go-loadbalancer
Run with Docker Compose

Bash

docker-compose up --build
Test the Load Balancer Open your browser to http://localhost:8000 or use curl:

Bash

curl http://localhost:8000
You will see the response cycle through backend-1, backend-2, and backend-3.

⚙️ Manual Setup (Local)
If you don't have Docker, you can run it locally with Go installed.

Start the Mock Servers Open 3 separate terminals and run:

Bash

go run single_server.go -p 8081
go run single_server.go -p 8082
go run single_server.go -p 8083
Start the Load Balancer In a new terminal:

Bash

# By default, it looks for servers on localhost:8081, 8082, 8083

go run main.go
🧠 Key Learnings & Concepts
Reverse Proxying: implemented using httputil.ReverseProxy to intercept and forward requests.

Atomic Operations: Used atomic.AddUint64 for the request counter to avoid race conditions in high-throughput scenarios, which is faster than standard Mutex locking.

Deadlock Prevention: Carefully managed RWMutex locks when reading/updating server health status to ensure the system never hangs.

Containerization: Configured multi-stage Docker builds to create a lightweight Alpine-based production image.

📸 Screenshots
(The system detecting backend servers and health status)
![alt text](image.png)
![alt text](image-1.png)
![alt text](image-2.png)
📝 License
This project is licensed under the MIT License.
