# Round-Robin Load Balancer

A minimal HTTP load balancer written in Go — built to understand how reverse proxies and load balancing work under the hood.

## How it works

```
Client
  │
  ▼
Load Balancer :8080   ← single entry point
  │
  ├──▶ Backend A :9001
  ├──▶ Backend B :9002
  └──▶ Backend C :9003
```

Incoming requests are distributed across backends using **round-robin**. A background goroutine runs health checks every 5 seconds — dead backends are automatically skipped until they recover.

## Features

- Round-robin load balancing
- Active health checks via `/ping` endpoint
- Automatic dead backend bypass
- Configurable via environment variables
- Docker Compose setup for local testing

## Quick start

```bash
git clone https://github.com/doguhanniltextra/round-robin-load-balancer-prototype
cd round-robin-load-balancer-prototype
docker compose up --build
```

Then hit the load balancer:

```bash
# Each request goes to a different backend
curl http://localhost:8080/

# Run multiple times to see round-robin in action
for i in {1..6}; do curl -s http://localhost:8080/ | grep -o "Backend [A-C]"; done
```

## Configuration

The load balancer is configured via environment variables:

| Variable          | Default                                              | Description                        |
|-------------------|------------------------------------------------------|------------------------------------|
| `BACKENDS`        | `http://backend-a:9001,...` | Comma-separated list of backend URLs |
| `PORT`            | `8080`                                               | Port to listen on                  |
| `HEALTH_INTERVAL` | `5s`                                                 | How often to check backend health  |

Example with custom backends:

```bash
BACKENDS=http://localhost:9001,http://localhost:9002 \
HEALTH_INTERVAL=10s \
go run ./load-balancer/
```

## Health checks

The load balancer sends a `GET /ping` request to each backend every `HEALTH_INTERVAL`. If the response is not `200 OK`, the backend is marked as down and skipped until it recovers.

```
[health] backend-a:9001 is up
[health] backend-b:9002 is down      ← marked dead
[lb]     skipping backend-b (down)   ← requests bypass it
[lb]     forwarding to backend-c
```

To simulate a backend failure:

```bash
docker stop backend-b
# watch the logs — backend-b will be bypassed automatically
```

## Project structure

```
.
├── README.md
├── .gitignore
├── docker-compose.yml
├── reverse-proxy/
│   ├── main.go        # config, server startup, request routing
│   ├── types.go       # Backend struct
│   ├── health.go      # health check logic
│   ├── tls.go         # self-signed TLS certificate generator
│   ├── go.mod
│   └── Dockerfile
└── backend/
    ├── main.go        # simple HTTP server (name + color from env)
    ├── go.mod
    └── Dockerfile
```

## Why

Built as a hands-on exercise while studying system design concepts (load balancing, health checks, reverse proxies). The goal was to understand what tools like Nginx and Traefik do internally, by implementing it from scratch.
