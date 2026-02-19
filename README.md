# Texas Hold'em Poker Hand Evaluator

A distributed poker hand evaluation application built with Go backend and Flutter frontend, containerized with Docker and deployed to Google Kubernetes Engine (GKE).

## Project Structure

```
.
├── backend/          # Go backend service
│   ├── api.go       # REST API endpoints
│   ├── card.go      # Card parsing and representation
│   ├── hand.go      # Hand evaluation logic
│   ├── montecarlo.go # Monte Carlo simulation
│   ├── Dockerfile   # Backend container image
│   └── go.mod       # Go dependencies
├── frontend/         # Flutter frontend application
│   ├── lib/
│   │   └── main.dart # Flutter UI code
│   ├── pubspec.yaml # Flutter dependencies
│   └── Dockerfile   # Frontend container image
├── k8s/             # Kubernetes manifests
│   ├── namespace.yaml
│   ├── backend-deployment.yaml
│   ├── backend-service.yaml
│   ├── frontend-deployment.yaml
│   └── frontend-service.yaml
├── scripts/         # Deployment scripts
│   ├── deploy.sh    # Deploy to GKE
│   └── cleanup.sh   # Cleanup GKE resources
└── README.md        # This file
```

## Features

### Backend API Endpoints

1. **POST /api/evaluate** - Evaluate best hand from 2 hole cards + 0-5 community cards
   ```json
   {
     "holeCards": ["HA", "HK"],
     "communityCards": ["HQ", "HJ", "HT"]
   }
   ```

2. **POST /api/compare** - Compare two hands and determine winner
   ```json
   {
     "player1HoleCards": ["HA", "HK"],
     "player2HoleCards": ["H9", "H8"],
     "communityCards": ["HQ", "HJ", "HT", "H7", "H6"]
   }
   ```

3. **POST /api/win-probability** - Calculate win probability using Monte Carlo simulation
   ```json
   {
     "holeCards": ["HA", "HK"],
     "communityCards": ["HQ", "HJ", "HT"],
     "numPlayers": 2,
     "numSimulations": 10000
   }
   ```

4. **GET /api/health** - Health check endpoint

### Card Format

Cards are specified as 2-character strings:
- First character: Suit (H=Hearts, D=Diamonds, C=Clubs, S=Spades)
- Second character: Rank (2-9, T=Ten, J=Jack, Q=Queen, K=King, A=Ace)

Examples: `HA` (Heart-Ace), `S7` (Spade-7), `CT` (Club-Ten)

## Prerequisites

- Go 1.21+
- Flutter SDK 3.16+
- Docker
- kubectl
- Google Cloud SDK (gcloud)
- GKE cluster with amd64 nodes

## Local Development

### Backend

```bash
cd backend
go mod download
go run .
```

The backend will start on `http://localhost:8080`

### Frontend

```bash
cd frontend
flutter pub get
flutter run -d chrome
```

## Building Docker Images

### Backend

```bash
cd backend
docker build -t poker-backend:latest --platform linux/amd64 .
```

### Frontend

```bash
cd frontend
docker build -t poker-frontend:latest --platform linux/amd64 .
```

## Testing

Run backend tests:

```bash
cd backend
go test -v ./...
```

## Deployment to GKE

### 1. Set Required Environment Variables

Only two environment variables are required:

```bash
export GCP_PROJECT_ID="your-project-id"
export GCP_REGION="us-central1"
```

### 2. Deploy Application

```bash
./scripts/deploy.sh
```

The script will automatically:
1. Validate inputs (PROJECT_ID and REGION)
2. Check requirements (docker, kubectl, gcloud)
3. Enable required Google Cloud APIs
4. Authenticate with GCP
5. **Create GKE cluster** if it doesn't exist (named `poker-cluster`)
6. Configure image registry (Google Container Registry)
7. Build and push Docker images
8. **Create namespace** (`poker-app`)
9. Deploy to Kubernetes
10. Show service information and external IP

**Note**: Cluster creation takes 5-10 minutes. Subsequent deployments will use the existing cluster.

### 4. Access the Application

After deployment, get the external IP:

```bash
kubectl get service poker-frontend-service -n poker-app
```

Access the application at `http://<EXTERNAL_IP>`

## Cleanup

To remove all resources:

```bash
export GCP_PROJECT_ID="your-project-id"
./scripts/cleanup.sh
```

This will:
1. Validate PROJECT_ID is provided
2. Delete all Kubernetes resources in the `poker-app` namespace
3. Optionally delete Docker images from Google Container Registry

**Note**: The cleanup script does NOT delete the GKE cluster. To delete the cluster manually:
```bash
gcloud container clusters delete poker-cluster --region=us-central1
```

## Hand Rankings

1. Royal Flush (A-K-Q-J-10, all same suit)
2. Straight Flush (five consecutive cards, all same suit)
3. Four of a Kind
4. Full House (three of a kind + pair)
5. Flush (five cards, all same suit)
6. Straight (five consecutive cards)
7. Three of a Kind
8. Two Pair
9. One Pair
10. High Card

## Architecture

- **Backend**: Go REST API with poker hand evaluation logic
- **Frontend**: Flutter web application
- **Containerization**: Multi-stage Docker builds for both services
- **Orchestration**: Kubernetes with:
  - Backend: ClusterIP service (internal)
  - Frontend: LoadBalancer service (external)
  - Nginx in frontend container proxies `/api` requests to backend service
  - Health checks and resource limits configured

## Notes

- Backend images are built for `linux/amd64` platform (GKE node architecture)
- Frontend uses Flutter web renderer
- API requests are proxied through nginx in the frontend container
- Health checks ensure pods are ready before receiving traffic
- Resource limits prevent resource exhaustion
