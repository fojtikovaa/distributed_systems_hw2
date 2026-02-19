# Quick Start Guide

## Prerequisites Check

```bash
# Verify all tools are installed
docker --version
kubectl version --client
gcloud --version
go version
flutter --version
```

## Local Development (5 minutes)

### Backend
```bash
cd backend
go mod download
go run .
# Server running on http://localhost:8080
```

### Frontend
```bash
cd frontend
flutter pub get
flutter run -d chrome
```

## Build Docker Images (5 minutes)

```bash
# Backend
cd backend
docker build -t poker-backend:latest --platform linux/amd64 .

# Frontend
cd ../frontend
docker build -t poker-frontend:latest --platform linux/amd64 .
```

## Deploy to GKE (10 minutes)

### 1. Set Environment Variables (Only PROJECT_ID and REGION required)
```bash
export GCP_PROJECT_ID="your-project-id"
export GCP_REGION="us-central1"
```

### 2. Deploy (Script will create cluster automatically if needed)
```bash
./scripts/deploy.sh
```

The script will automatically:
- Enable required Google Cloud APIs
- Create GKE cluster if it doesn't exist
- Configure image registry (GCR)
- Create namespace
- Build and push Docker images
- Deploy to Kubernetes

### 4. Get External IP
```bash
kubectl get service poker-frontend-service -n poker-app
```

## Test API

```bash
# Replace EXTERNAL_IP with actual IP
curl http://<EXTERNAL_IP>/api/health

curl -X POST http://<EXTERNAL_IP>/api/evaluate \
  -H "Content-Type: application/json" \
  -d '{"holeCards":["HA","HK"],"communityCards":["HQ","HJ","HT"]}'
```

## Cleanup

```bash
export GCP_PROJECT_ID="your-project-id"
./scripts/cleanup.sh
```

## Common Commands

```bash
# View pods
kubectl get pods -n poker-app

# View logs
kubectl logs -f deployment/poker-backend -n poker-app

# Scale deployment
kubectl scale deployment poker-backend --replicas=3 -n poker-app

# Port forward (for local testing)
kubectl port-forward service/poker-backend-service 8080:8080 -n poker-app
```
