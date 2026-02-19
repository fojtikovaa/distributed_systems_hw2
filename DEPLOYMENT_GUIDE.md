# Step-by-Step Deployment Guide

This guide walks you through the entire project from development to deployment on Google Kubernetes Engine.

## Overview

We're building a Texas Hold'em poker hand evaluation application with:
- **Backend**: Go REST API for poker calculations
- **Frontend**: Flutter web application
- **Containerization**: Docker images for both services
- **Orchestration**: Kubernetes on Google Cloud Platform

## Step 1: Understanding the Architecture

### Backend (Go)
- **Purpose**: Handles all poker logic and calculations
- **Key Components**:
  - `card.go`: Parses card strings (e.g., "HA" = Heart-Ace)
  - `hand.go`: Evaluates best 5-card hand from 7 cards (2 hole + 5 community)
  - `montecarlo.go`: Runs Monte Carlo simulations for win probability
  - `api.go`: REST API endpoints using Gorilla Mux

### Frontend (Flutter)
- **Purpose**: User interface for interacting with the backend
- **Features**: Three tabs for different operations
  - Evaluate Hand
  - Compare Hands
  - Win Probability

### Containerization
- **Backend Dockerfile**: Multi-stage build
  1. Build stage: Compiles Go binary for linux/amd64
  2. Runtime stage: Minimal Alpine image with just the binary
- **Frontend Dockerfile**: Multi-stage build
  1. Build stage: Installs Flutter SDK, builds web app
  2. Runtime stage: Nginx serves static files and proxies API requests

### Kubernetes
- **Namespace**: `poker-app` (isolates our resources)
- **Backend**: 
  - Deployment with 2 replicas
  - ClusterIP service (internal only)
  - Health checks configured
- **Frontend**:
  - Deployment with 2 replicas
  - LoadBalancer service (external access)
  - Nginx proxies `/api/*` to backend service

## Step 2: Local Development Setup

### Backend Setup

1. **Navigate to backend directory**:
   ```bash
   cd backend
   ```

2. **Download dependencies** (requires network):
   ```bash
   go mod download
   ```

3. **Run the server**:
   ```bash
   go run .
   ```
   Server starts on `http://localhost:8080`

4. **Test the API**:
   ```bash
   curl -X POST http://localhost:8080/api/evaluate \
     -H "Content-Type: application/json" \
     -d '{"holeCards":["HA","HK"],"communityCards":["HQ","HJ","HT"]}'
   ```

### Frontend Setup

1. **Navigate to frontend directory**:
   ```bash
   cd frontend
   ```

2. **Get Flutter dependencies**:
   ```bash
   flutter pub get
   ```

3. **Run the app**:
   ```bash
   flutter run -d chrome
   ```

4. **Update API URL**: The frontend uses `/api` by default, which works when proxied through nginx. For local development, you may need to update `main.dart` to use `http://localhost:8080`.

## Step 3: Building Docker Images

### Why Multi-stage Builds?

- **Smaller images**: Only include runtime dependencies
- **Security**: Fewer attack surfaces
- **Performance**: Faster deployments

### Build Backend Image

```bash
cd backend
docker build -t poker-backend:latest --platform linux/amd64 .
```

**What happens**:
1. Uses `golang:1.21-alpine` as builder
2. Copies source code and compiles Go binary
3. Creates final image from `alpine:latest` (only ~10MB)
4. Copies compiled binary to final image

### Build Frontend Image

```bash
cd frontend
docker build -t poker-frontend:latest --platform linux/amd64 .
```

**What happens**:
1. Installs Flutter SDK in Ubuntu container
2. Builds Flutter web app (`flutter build web`)
3. Creates final image from `nginx:alpine`
4. Copies built web files to nginx html directory
5. Configures nginx to proxy `/api` requests to backend

**Note**: `--platform linux/amd64` is required because GKE nodes are amd64 architecture.

## Step 4: Testing Docker Images Locally

### Test Backend

```bash
docker run -p 8080:8080 poker-backend:latest
curl http://localhost:8080/api/health
```

### Test Frontend

```bash
# Start backend first
docker run -d --name backend -p 8080:8080 poker-backend:latest

# Start frontend (it will proxy to backend)
docker run -p 80:80 --link backend poker-frontend:latest
```

Visit `http://localhost` in your browser.

## Step 5: Google Cloud Setup

### Prerequisites

1. **Install Google Cloud SDK**:
   ```bash
   # Already installed per requirements
   gcloud --version
   ```

2. **Authenticate**:
   ```bash
   gcloud auth login
   gcloud auth application-default login
   ```

3. **Set Project**:
   ```bash
   gcloud config set project YOUR_PROJECT_ID
   ```

4. **Enable Required APIs**:
   ```bash
   gcloud services enable container.googleapis.com
   gcloud services enable containerregistry.googleapis.com
   ```

### GKE Cluster Creation

**The cluster is automatically created by the deployment script if it doesn't exist.**

The script creates a cluster with these specifications:
- **Name**: `poker-cluster` (auto-generated)
- **Region**: Uses the `GCP_REGION` you provide
- **Machine type**: `e2-medium` (2 vCPU, 4GB RAM)
- **Initial nodes**: 2
- **Autoscaling**: 1-3 nodes based on load
- **Auto-repair**: Enabled
- **Auto-upgrade**: Enabled

**Note**: Cluster creation takes 5-10 minutes on first deployment. Subsequent deployments will use the existing cluster.

**Cost considerations**: 
- e2-medium: ~$0.033/hour per node
- 2 nodes: ~$48/month (if running 24/7)
- Consider using preemptible nodes for cost savings (requires manual cluster creation)

## Step 6: Understanding Kubernetes Manifests

### Namespace (`namespace.yaml`)
- Isolates our application resources
- Makes cleanup easier

### Backend Deployment (`backend-deployment.yaml`)
- **Replicas**: 2 (for high availability)
- **Image**: Will be updated by deploy script
- **Resources**: 
  - Requests: Minimum resources guaranteed
  - Limits: Maximum resources allowed
- **Health Checks**:
  - Liveness: Restarts pod if unhealthy
  - Readiness: Only routes traffic when ready

### Backend Service (`backend-service.yaml`)
- **Type**: ClusterIP (internal only)
- **Port**: 8080
- **Selector**: Routes to pods with `app: poker-backend` label

### Frontend Deployment (`frontend-deployment.yaml`)
- Similar to backend but serves web content
- Port 80 (HTTP)

### Frontend Service (`frontend-service.yaml`)
- **Type**: LoadBalancer (external access)
- Creates a Google Cloud Load Balancer
- Provides external IP address

## Step 7: Deployment Process

### Understanding `deploy.sh`

The deployment script performs these steps automatically:

1. **Validate Inputs**: Ensures PROJECT_ID and REGION are provided

2. **Check Requirements**: Verifies docker, kubectl, gcloud are installed

3. **Setup GCP Project**:
   - Sets the GCP project
   - Enables required APIs (Container API, Container Registry API, Compute API)

4. **Authenticate GCP**: 
   - Checks if already authenticated, prompts if not
   - Configures Docker authentication for GCR

5. **Setup GKE Cluster**:
   - **Checks if cluster exists** (`poker-cluster`)
   - **Creates cluster if it doesn't exist** (takes 5-10 minutes)
   - Gets GKE credentials

6. **Build and Push Images**:
   - Builds Docker images with `--platform linux/amd64`
   - Tags with GCR format: `gcr.io/PROJECT_ID/image-name:latest`
   - Pushes to Google Container Registry
   - Updates Kubernetes manifests with image names

7. **Setup Namespace**:
   - Creates namespace `poker-app` if it doesn't exist

8. **Deploy to Kubernetes**:
   - Applies all manifests
   - Waits for deployments to be ready

9. **Show Status**:
   - Displays pod status
   - Shows service information
   - Provides external IP (if available)

### Running Deployment

**Only two environment variables are required:**

```bash
# Set environment variables (only PROJECT_ID and REGION)
export GCP_PROJECT_ID="your-project-id"
export GCP_REGION="us-central1"

# Run deployment (script handles everything else)
./scripts/deploy.sh
```

**Auto-generated values:**
- Cluster name: `poker-cluster`
- Image registry: `gcr.io` (Google Container Registry)
- Namespace: `poker-app`
- Machine type: `e2-medium`
- Number of nodes: 2 (with autoscaling 1-3)

**Expected output**:
- Build logs for both images
- Push confirmations
- Kubernetes apply confirmations
- Pod status showing "Running"
- External IP address

### Troubleshooting Deployment

**Issue**: Images not found
- **Solution**: Ensure images are pushed to GCR and manifests reference correct image names

**Issue**: Pods not starting
- **Solution**: Check logs with `kubectl logs -f deployment/poker-backend -n poker-app`

**Issue**: External IP pending
- **Solution**: LoadBalancer provisioning takes 1-2 minutes. Wait and check again.

## Step 8: Accessing the Application

### Get External IP

```bash
kubectl get service poker-frontend-service -n poker-app
```

Look for `EXTERNAL-IP` column. It may show `<pending>` initially.

### Access Application

Once external IP is available:
```
http://<EXTERNAL_IP>
```

### Verify Backend

```bash
# Port-forward to backend (for testing)
kubectl port-forward service/poker-backend-service 8080:8080 -n poker-app

# Test API
curl http://localhost:8080/api/health
```

## Step 9: Monitoring and Maintenance

### View Logs

```bash
# Backend logs
kubectl logs -f deployment/poker-backend -n poker-app

# Frontend logs
kubectl logs -f deployment/poker-frontend -n poker-app

# Specific pod logs
kubectl logs <pod-name> -n poker-app
```

### Check Pod Status

```bash
kubectl get pods -n poker-app
kubectl describe pod <pod-name> -n poker-app
```

### Scale Deployments

```bash
# Scale backend to 3 replicas
kubectl scale deployment poker-backend --replicas=3 -n poker-app

# Scale frontend to 3 replicas
kubectl scale deployment poker-frontend --replicas=3 -n poker-app
```

### Update Application

1. Make code changes
2. Rebuild images with new tags (e.g., `:v2`)
3. Update manifests with new image tags
4. Apply manifests: `kubectl apply -f k8s/ -n poker-app`
5. Kubernetes will perform rolling update automatically

## Step 10: Cleanup

### Understanding `cleanup.sh`

The cleanup script:
1. Validates PROJECT_ID is provided
2. Confirms deletion (safety check)
3. Deletes all Kubernetes resources in namespace
4. Optionally deletes Docker images from GCR

### Running Cleanup

```bash
export GCP_PROJECT_ID="your-project-id"
./scripts/cleanup.sh
```

**Note**: The cleanup script does NOT delete the GKE cluster. To delete the cluster manually:
```bash
gcloud container clusters delete poker-cluster --region=us-central1
```

**What gets deleted**:
- All pods, services, deployments in `poker-app` namespace
- The namespace itself
- Optionally: Docker images from GCR

**What doesn't get deleted**:
- GKE cluster (delete manually if needed)
- Persistent volumes (if any)

### Manual Cleanup

```bash
# Delete namespace (deletes everything in it)
kubectl delete namespace poker-app

# Delete cluster (if you want to remove everything)
gcloud container clusters delete poker-cluster --region=us-central1
```

## Step 11: Testing the Application

### Test Cases Included

The `backend/hand_test.go` file includes tests for:
- Card parsing
- Hand evaluation (all hand types)
- Hand comparison
- Monte Carlo simulation

Run tests:
```bash
cd backend
go test -v ./...
```

### Manual API Testing

**Evaluate Hand**:
```bash
curl -X POST http://<EXTERNAL_IP>/api/evaluate \
  -H "Content-Type: application/json" \
  -d '{
    "holeCards": ["HA", "HK"],
    "communityCards": ["HQ", "HJ", "HT"]
  }'
```

**Compare Hands**:
```bash
curl -X POST http://<EXTERNAL_IP>/api/compare \
  -H "Content-Type: application/json" \
  -d '{
    "player1HoleCards": ["HA", "HK"],
    "player2HoleCards": ["H9", "H8"],
    "communityCards": ["HQ", "HJ", "HT", "H7", "H6"]
  }'
```

**Win Probability**:
```bash
curl -X POST http://<EXTERNAL_IP>/api/win-probability \
  -H "Content-Type: application/json" \
  -d '{
    "holeCards": ["HA", "HK"],
    "communityCards": ["HQ", "HJ", "HT"],
    "numPlayers": 2,
    "numSimulations": 10000
  }'
```

## Architecture Decisions Explained

### Why Go for Backend?
- Fast compilation and execution
- Excellent for CPU-intensive calculations (Monte Carlo)
- Small binary size
- Good concurrency support

### Why Flutter for Frontend?
- Single codebase for web/mobile
- Modern UI framework
- Good performance
- Matches TempConv project requirements

### Why Multi-stage Docker Builds?
- Reduces image size significantly
- Improves security (fewer packages)
- Faster deployments

### Why Kubernetes?
- Automatic scaling
- Self-healing (restarts failed pods)
- Rolling updates (zero downtime)
- Resource management
- Service discovery

### Why LoadBalancer for Frontend?
- Provides external IP automatically
- Handles SSL termination (can add later)
- Integrates with GCP networking

### Why ClusterIP for Backend?
- Backend should not be directly accessible
- Only frontend needs to reach it
- More secure (no external exposure)

## Common Issues and Solutions

### Issue: "ImagePullBackOff"
- **Cause**: Image not found or authentication failed
- **Solution**: Check image name in manifests, ensure GCR authentication

### Issue: "CrashLoopBackOff"
- **Cause**: Application crashing on startup
- **Solution**: Check logs, verify environment variables, check resource limits

### Issue: "Pending" External IP
- **Cause**: LoadBalancer provisioning takes time
- **Solution**: Wait 1-2 minutes, check quota limits

### Issue: Frontend can't reach backend
- **Cause**: Service name mismatch or network policy
- **Solution**: Verify service name in nginx config matches Kubernetes service name

## Next Steps

1. **Add HTTPS**: Configure SSL certificate for LoadBalancer
2. **Add Monitoring**: Integrate with Google Cloud Monitoring
3. **Add Logging**: Use Cloud Logging for centralized logs
4. **Add CI/CD**: Automate builds and deployments
5. **Add Ingress**: Use Ingress controller for better routing
6. **Add Secrets**: Store sensitive data in Kubernetes secrets
7. **Add ConfigMaps**: Externalize configuration

## Cost Optimization

- Use preemptible nodes for non-production
- Set up cluster autoscaling
- Use smaller machine types for development
- Delete cluster when not in use
- Use Cloud Run for serverless alternative (if applicable)
