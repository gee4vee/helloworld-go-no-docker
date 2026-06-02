# Universal Hello World Go Application

A flexible Go application that can run in multiple contexts including IBM Cloud Code Engine, Virtual Server Instances (VSI), Docker containers, Kubernetes clusters, and local development environments.

## Features

- **Environment Detection**: Automatically detects and adapts to the runtime environment
- **Environment-Specific Messages**: Displays unique ASCII art and messages based on deployment context
- **Flexible Port Configuration**: Configurable port via `PORT` environment variable (defaults to 8080)
- **Multiple Run Modes**: Supports HTTP server, batch jobs, and fleet tasks
- **Health Checks**: Built-in `/health` and `/ready` endpoints
- **Debug Mode**: Comprehensive debugging capabilities
- **File Upload**: Optional bucket/storage integration
- **Graceful Shutdown**: Proper signal handling for clean shutdowns

## Supported Environments

The application automatically detects the runtime environment and displays a customized message:

- **IBM Cloud Code Engine**: Apps, Jobs, and Fleets
  - Message: "🚀 Running on IBM Cloud Code Engine - Serverless at its finest!"
  
- **Kubernetes**: K8s clusters (including OpenShift)
  - Message: "☸️  Running on Kubernetes - Orchestrated and scalable!"
  
- **Docker Containers**: Containerized deployments
  - Message: "🐳 Running in Docker - Containerized and portable!"
  
- **Virtual Server Instances (VSI)**: Any Linux/Unix server
  - Message: "🖥️  Running on Virtual Server Instance - Reliable and dedicated!"
  
- **Local Development**: Run directly on your machine
  - Message: "💻 Running locally - Development mode!"

## Quick Start

### Prerequisites

- Go 1.21 or later

### Build

```bash
go build -o helloworld-universal helloworld-universal.go
```

### Run Locally

```bash
# Basic run (defaults to port 8080)
./helloworld-universal

# Custom port
PORT=3000 ./helloworld-universal

# With custom message
TARGET="Developer" ./helloworld-universal

# With debug output
DEBUG=true ./helloworld-universal
```

Access the application at `http://localhost:8080` (or your configured port).

## Deployment Scenarios

### 1. Virtual Server Instance (VSI)

#### Option A: Direct Binary Deployment

```bash
# On your VSI, build the application
go build -o helloworld-universal helloworld-universal.go

# Create a systemd service file
sudo tee /etc/systemd/system/helloworld.service > /dev/null <<EOF
[Unit]
Description=Hello World Universal Go Application
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/helloworld
Environment="PORT=8080"
Environment="APP_NAME=helloworld-vsi"
Environment="APP_VERSION=1.0.0"
ExecStart=/opt/helloworld/helloworld-universal
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
EOF

# Enable and start the service
sudo systemctl daemon-reload
sudo systemctl enable helloworld
sudo systemctl start helloworld
sudo systemctl status helloworld
```

#### Option B: Using Docker on VSI

```bash
# Create Dockerfile (see Docker section below)
docker build -t helloworld-universal .
docker run -d -p 8080:8080 --name helloworld helloworld-universal
```

### 2. IBM Cloud Code Engine

#### Deploy as Application

```bash
# Build and push to container registry
ibmcloud cr login
docker build -t us.icr.io/<namespace>/helloworld-universal:latest .
docker push us.icr.io/<namespace>/helloworld-universal:latest

# Deploy to Code Engine
ibmcloud ce application create \
  --name helloworld-universal \
  --image us.icr.io/<namespace>/helloworld-universal:latest \
  --port 8080 \
  --min-scale 1 \
  --max-scale 10 \
  --cpu 0.25 \
  --memory 0.5G \
  --env TARGET=CodeEngine
```

#### Deploy as Job

```bash
ibmcloud ce job create \
  --name helloworld-job \
  --image us.icr.io/<namespace>/helloworld-universal:latest \
  --env JOB_INDEX=0 \
  --env JOB_ARRAY_SIZE=1 \
  --env JOB_MODE=task

# Run the job
ibmcloud ce jobrun submit --job helloworld-job
```

### 3. Docker Container

Create a `Dockerfile`:

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY helloworld-universal.go .

RUN go build -o helloworld-universal helloworld-universal.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates curl

WORKDIR /root/

COPY --from=builder /app/helloworld-universal .

EXPOSE 8080

CMD ["./helloworld-universal"]
```

Build and run:

```bash
docker build -t helloworld-universal .
docker run -p 8080:8080 -e TARGET="Docker" helloworld-universal
```

### 4. Kubernetes

Create a `deployment.yaml`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: helloworld-universal
spec:
  replicas: 2
  selector:
    matchLabels:
      app: helloworld
  template:
    metadata:
      labels:
        app: helloworld
    spec:
      containers:
      - name: helloworld
        image: helloworld-universal:latest
        ports:
        - containerPort: 8080
        env:
        - name: PORT
          value: "8080"
        - name: APP_NAME
          value: "helloworld-k8s"
        - name: TARGET
          value: "Kubernetes"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: helloworld-service
spec:
  selector:
    app: helloworld
  ports:
  - protocol: TCP
    port: 80
    targetPort: 8080
  type: LoadBalancer
```

Deploy:

```bash
kubectl apply -f deployment.yaml
```

## Environment Variables

### Core Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | HTTP server port | `8080` |
| `APP_NAME` | Application name | hostname or `helloworld-app` |
| `APP_VERSION` | Application version | `v1.0.0` |
| `BASE_URL` | Base URL for the application | Auto-detected |
| `TARGET` | Target name for greeting | `World` |
| `MSG` | Custom message (overrides TARGET) | `Hello {TARGET} from` |

### Behavior Control

| Variable | Description | Default |
|----------|-------------|---------|
| `DEBUG` | Enable debug logging | `false` |
| `SHOW` | Show all environment variables | `false` |
| `HTTP_DELAY` | Delay (seconds) before starting server | `0` |
| `SLEEP` | Sleep duration for jobs (seconds or "RANDOM") | `0` |

### Job/Fleet Mode

| Variable | Description | Required For |
|----------|-------------|--------------|
| `JOB_INDEX` | Job array index | Batch Jobs |
| `JOB_ARRAY_SIZE` | Total number of jobs | Batch Jobs |
| `JOB_MODE` | Job mode: `task` or `daemon` | Jobs |
| `CE_TASK_INDEX` | Fleet task index | Fleet Tasks |
| `CE_TASK_ID` | Fleet task ID | Fleet Tasks |
| `CE_FLEET_NAME` | Fleet name | Fleet Tasks |

### Testing/Debugging

| Variable | Description |
|----------|-------------|
| `CRASH` | Force application to crash on startup |
| `FAIL` | Force application to fail on startup |
| `SUCCESS_RATE` | Random success rate (0.0-1.0) |

## API Endpoints

### Main Endpoints

- `GET /` - Main application endpoint, displays welcome message
- `GET /health` - Health check endpoint (returns JSON)
- `GET /ready` - Readiness check endpoint (returns JSON)

### Query Parameters

- `?debug` - Enable debug output for this request
- `?show` - Show all environment variables for this request
- `?sleep=N` - Sleep for N seconds before responding
- `?crash` - Crash the application
- `?fail[=CODE]` - Return HTTP error (default 500)

### Bucket/Storage Endpoints (if mounted)

- `GET /bucket/` - Bucket explorer landing page
- `POST /bucket/upload` - Upload file to bucket
- `GET /bucket/files/` - Browse uploaded files

## Examples

### Test Health Endpoint

```bash
curl http://localhost:8080/health
# {"status":"healthy","app":"helloworld-app","revision":"v1.0.0","environment":"Local"}
```

### Custom Message

```bash
TARGET="VSI User" ./helloworld-universal
# Displays: "Hello VSI User from"
```

### Debug Mode

```bash
DEBUG=true ./helloworld-universal
# Shows detailed logging including all environment variables
```

### Simulate Failure

```bash
# Random 50% success rate
SUCCESS_RATE=0.5 ./helloworld-universal

# Force crash
CRASH=true ./helloworld-universal
```

### Test Sleep Functionality

```bash
curl "http://localhost:8080/?sleep=5"
# Response delayed by 5 seconds
```

## Differences from Code Engine-Specific Version

This universal version includes the following enhancements:

1. **Environment Detection**: Automatically detects runtime environment (Code Engine, Kubernetes, Docker, VSI, Local)
2. **Flexible Port Configuration**: Uses `PORT` environment variable instead of hardcoded 8080
3. **Graceful Fallbacks**: All Code Engine-specific variables have fallbacks for other environments
4. **Generic Naming**: Uses `APP_NAME` and `APP_VERSION` as alternatives to Code Engine variables
5. **Enhanced Health Checks**: Added `/health` and `/ready` endpoints for better monitoring
6. **Better Logging**: Environment-aware logging that works in all contexts
7. **Systemd Ready**: Can be easily deployed as a systemd service on VSI

## Monitoring and Logging

### View Logs

**VSI (systemd):**
```bash
sudo journalctl -u helloworld -f
```

**Docker:**
```bash
docker logs -f <container-id>
```

**Kubernetes:**
```bash
kubectl logs -f deployment/helloworld-universal
```

**Code Engine:**
```bash
ibmcloud ce app logs --name helloworld-universal --follow
```

## Troubleshooting

### Application Won't Start

1. Check if port is already in use:
   ```bash
   lsof -i :8080
   ```

2. Try a different port:
   ```bash
   PORT=3000 ./helloworld-universal
   ```

### Can't Access Application

1. Check firewall rules (VSI):
   ```bash
   sudo ufw allow 8080/tcp
   ```

2. Verify application is listening:
   ```bash
   netstat -tlnp | grep 8080
   ```

### Debug Mode Not Working

Ensure DEBUG is set correctly:
```bash
export DEBUG=true
./helloworld-universal
```

## License

This is a sample application for demonstration purposes.

## Contributing

Feel free to modify and extend this application for your specific use case.
