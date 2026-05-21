# Flashcrowd API Protector

An enterprise-grade, highly concurrent adaptive rate-limiting backend system built in Go. Designed to seamlessly handle the "Flash Crowd Problem" by dynamically scaling traffic limits based on real-time global server load.

![Go](https://img.shields.io/badge/go-%2300ADD8.svg?style=for-the-badge&logo=go&logoColor=white)
![System Design](https://img.shields.io/badge/System%20Design-Enterprise-brightgreen?style=for-the-badge)

## Key Features
- **Adaptive Control Loop**: Monitors global traffic in real-time. Automatically clamps down limits during sudden traffic spikes and relaxes them during normal loads.
- **Thread-Safe Token Bucket**: Custom-built, zero-dependency token bucket algorithm utilizing pure Go concurrency (`sync.RWMutex`, `sync/atomic`).
- **Priority Access (VIPs)**: Whitelisted premium clients (authenticated via `X-API-Key`) completely bypass adaptive throttling, ensuring your most critical business operations never degrade.
- **Enterprise Live Dashboard**: A stunning, real-time glassmorphism web UI featuring live Chart.js traffic graphs, memory usage stats, and system event logs.
- **Graceful Shutdown**: Utilizes `context.Context` to safely drain active connections during system restarts.

## Architecture

The system sits as a middleware layer in front of your protected API resources. It maintains a moving average of global traffic and independently manages thread-safe token buckets for every unique client.

```mermaid
graph TD
    Client1(Normal Client) -->|HTTP GET| Middleware
    Client2(Normal Client) -->|HTTP GET| Middleware
    VIP(Premium Client) -->|HTTP GET with X-API-Key| Middleware
    
    subgraph "Flashcrowd API Protector (Go)"
        Middleware[Rate Limit Middleware]
        Adaptive[Adaptive Manager]
        Metrics[Metrics Collector]
        
        Middleware -->|Check Client| Adaptive
        Adaptive -->|Query Limit| Bucket[Client Token Buckets]
        Adaptive -->|Tick/Update| GlobalLoad[Global Traffic Monitor]
        
        GlobalLoad -->|Spike Detected| Throttler[Clamp Limits to 5 req/s]
        GlobalLoad -->|Normal Load| Relaxer[Relax Limits to 50 req/s]
        
        Adaptive -->|Log Stats| Metrics
    end
    
    Middleware -->|200 OK| API[Protected Backend Resource]
    Middleware -.->|429 Too Many Requests| Client1
    
    Metrics --> Dashboard[Live Web Dashboard]
```

## Getting Started

### Prerequisites
- Go 1.21 or higher
- [hey](https://github.com/rakyll/hey) (HTTP load testing tool)

### Starting the Server
Start the server using Go (or `make run`):
```bash
go run .\cmd\server\main.go
```
Once started, open the Live Dashboard in your browser: **[http://localhost:8080/dashboard/](http://localhost:8080/dashboard/)**

## How to Demo the System

You can use the `hey` tool to fire a 10-second traffic spike and watch the system react in real-time. 

### 1. The Normal User Attack (Throttled)
Simulate 50 concurrent normal users attacking the API for 10 seconds:
```bash
hey -z 10s -c 50 http://localhost:8080/api/resource
```
**What happens:** The dashboard detects the spike instantly. The system goes into "Lockdown Mode" (turning the dashboard red) and clamps the limit down to **5 req/s**. The live graph will show thousands of blocked requests protecting your backend.

### 2. The VIP Priority User (Bypass)
Simulate 50 concurrent VIP users attacking the API using their secret API Key:
```bash
hey -z 10s -c 50 -H "X-API-Key: vip-token-123" http://localhost:8080/api/resource
```
**What happens:** The global system detects the spike and goes into lockdown to protect the server (dashboard turns red). **HOWEVER**, because the client provided the VIP token, they bypass the lockdown and continue to get a massive **50 req/s** throughput. You will see the "Allowed Requests" skyrocket compared to the normal user!
