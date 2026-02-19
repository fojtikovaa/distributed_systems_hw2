#!/bin/bash

# Deployment script for Poker App to Google Kubernetes Engine (GKE)
# This script builds Docker images, pushes them to Google Container Registry,
# and deploys the application to GKE
#
# Usage: ./deploy.sh
# Required environment variables: GCP_PROJECT_ID, GCP_REGION

set -e  # Exit on error

# Configuration - Only PROJECT_ID and ZONE are required
PROJECT_ID="mimetic-union-485913-k5"
ZONE="us-central1-a"
REGION="us-central1"

# Auto-generated configuration
CLUSTER_NAME="poker-cluster"
IMAGE_REGISTRY="gcr.io"  # Google Container Registry
NAMESPACE="poker-app"
MACHINE_TYPE="e2-medium"
NUM_NODES=2
DISK_SIZE="30"
DISK_TYPE="pd-balanced"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Validate required inputs
validate_inputs() {
    if [ -z "$PROJECT_ID" ]; then
        print_error "GCP_PROJECT_ID environment variable is required!"
        echo "Usage: export GCP_PROJECT_ID=your-project-id && export GCP_REGION=us-central1 && ./deploy.sh"
        exit 1
    fi
    
    if [ -z "$REGION" ]; then
        print_error "GCP_REGION environment variable is required!"
        echo "Usage: export GCP_PROJECT_ID=your-project-id && export GCP_REGION=us-central1 && ./deploy.sh"
        exit 1
    fi
    
    print_info "Input validation passed!"
    print_info "Project ID: $PROJECT_ID"
    print_info "Region: $REGION"
}

# Check if required tools are installed
check_requirements() {
    print_info "Checking requirements..."
    
    command -v docker >/dev/null 2>&1 || { print_error "docker is required but not installed. Aborting."; exit 1; }
    command -v kubectl >/dev/null 2>&1 || { print_error "kubectl is required but not installed. Aborting."; exit 1; }
    command -v gcloud >/dev/null 2>&1 || { print_error "gcloud is required but not installed. Aborting."; exit 1; }
    
    print_info "All requirements met!"
}

# Setup GCP project and enable APIs
setup_gcp_project() {
    print_info "Setting up GCP project..."
    
    # Set project
    gcloud config set project "$PROJECT_ID" --quiet
    
    # Enable required APIs
    print_info "Enabling required Google Cloud APIs..."
    gcloud services enable container.googleapis.com --project="$PROJECT_ID" --quiet || true
    gcloud services enable containerregistry.googleapis.com --project="$PROJECT_ID" --quiet || true
    gcloud services enable compute.googleapis.com --project="$PROJECT_ID" --quiet || true
    
    print_info "APIs enabled successfully!"
}

# Authenticate with GCP
authenticate_gcp() {
    print_info "Authenticating with GCP..."
    
    # Check if already authenticated
    if ! gcloud auth list --filter=status:ACTIVE --format="value(account)" | grep -q .; then
        print_info "No active authentication found. Please authenticate..."
        gcloud auth login --no-browser
    else
        print_info "Already authenticated: $(gcloud auth list --filter=status:ACTIVE --format='value(account)')"
    fi
    
    # Configure Docker authentication for GCR
    gcloud auth configure-docker "$IMAGE_REGISTRY" --quiet
    print_info "GCP authentication successful!"
}

# Create or get GKE cluster
setup_gke_cluster() {
    print_info "Checking if GKE cluster exists: $CLUSTER_NAME..."
    
    if gcloud container clusters describe "$CLUSTER_NAME" --zone="$ZONE" --project="$PROJECT_ID" &>/dev/null; then
        print_info "Cluster $CLUSTER_NAME already exists."
        
        CLUSTER_STATUS=$(gcloud container clusters describe "$CLUSTER_NAME" \
            --zone="$ZONE" --project="$PROJECT_ID" \
            --format="value(status)" 2>/dev/null)
        
        if [ "$CLUSTER_STATUS" != "RUNNING" ]; then
            print_warn "Cluster status is $CLUSTER_STATUS (not RUNNING)."
            print_info "Attempting to start the cluster. This may take a few minutes..."
            
            NODE_POOL=$(gcloud container node-pools list \
                --cluster="$CLUSTER_NAME" --zone="$ZONE" --project="$PROJECT_ID" \
                --format="value(name)" | head -1)
            
            if [ -n "$NODE_POOL" ]; then
                print_info "Resizing node pool '$NODE_POOL' to $NUM_NODES nodes..."
                gcloud container clusters resize "$CLUSTER_NAME" \
                    --node-pool="$NODE_POOL" \
                    --num-nodes="$NUM_NODES" \
                    --zone="$ZONE" --project="$PROJECT_ID" \
                    --quiet || true
            fi
            
            print_info "Waiting for cluster to become RUNNING..."
            for i in $(seq 1 30); do
                CLUSTER_STATUS=$(gcloud container clusters describe "$CLUSTER_NAME" \
                    --zone="$ZONE" --project="$PROJECT_ID" \
                    --format="value(status)" 2>/dev/null)
                if [ "$CLUSTER_STATUS" = "RUNNING" ]; then
                    print_info "Cluster is now RUNNING!"
                    break
                fi
                echo "  Status: $CLUSTER_STATUS (attempt $i/30, waiting 10s...)"
                sleep 10
            done
            
            if [ "$CLUSTER_STATUS" != "RUNNING" ]; then
                print_error "Cluster did not reach RUNNING state. Current status: $CLUSTER_STATUS"
                print_error "You may need to start it manually in the GCP Console."
                exit 1
            fi
        else
            print_info "Cluster is RUNNING."
        fi
    else
        print_info "Cluster $CLUSTER_NAME does not exist. Creating new cluster..."
        print_info "This may take 5-10 minutes..."
        
        gcloud container clusters create "$CLUSTER_NAME" \
            --zone="$ZONE" \
            --machine-type="$MACHINE_TYPE" \
            --num-nodes="$NUM_NODES" \
            --disk-size="$DISK_SIZE" \
            --disk-type="$DISK_TYPE" \
            --enable-autoscaling \
            --min-nodes=1 \
            --max-nodes=3 \
            --enable-autorepair \
            --enable-autoupgrade \
            --project="$PROJECT_ID" \
            --quiet
        
        print_info "Cluster created successfully!"
    fi
    
    # Get credentials
    print_info "Getting GKE credentials for cluster: $CLUSTER_NAME..."
    gcloud container clusters get-credentials "$CLUSTER_NAME" --zone "$ZONE" --project "$PROJECT_ID"
    print_info "GKE credentials retrieved!"
}

# Build and push Docker images
build_and_push_images() {
    print_info "Building and pushing Docker images..."
    
    # Backend image
    BACKEND_IMAGE="$IMAGE_REGISTRY/$PROJECT_ID/poker-backend:latest"
    print_info "Building backend image: $BACKEND_IMAGE"
    docker build -t "$BACKEND_IMAGE" --platform linux/amd64 ./backend/
    docker push "$BACKEND_IMAGE"
    print_info "Backend image pushed successfully!"
    
    # Frontend image
    FRONTEND_IMAGE="$IMAGE_REGISTRY/$PROJECT_ID/poker-frontend:latest"
    print_info "Building frontend image: $FRONTEND_IMAGE"
    docker build -t "$FRONTEND_IMAGE" --platform linux/amd64 ./frontend/
    docker push "$FRONTEND_IMAGE"
    print_info "Frontend image pushed successfully!"
    
    # Update Kubernetes manifests with image names (idempotent: replaces entire image line)
    print_info "Updating Kubernetes manifests with image names..."
    sed -i.bak "s|image: .*poker-backend.*|image: $BACKEND_IMAGE|g" ./k8s/backend-deployment.yaml
    sed -i.bak "s|image: .*poker-frontend.*|image: $FRONTEND_IMAGE|g" ./k8s/frontend-deployment.yaml
    
    # Clean up backup files
    rm -f ./k8s/*.bak
}

# Setup namespace
setup_namespace() {
    print_info "Setting up namespace: $NAMESPACE..."
    
    # Create namespace if it doesn't exist
    if kubectl get namespace "$NAMESPACE" &>/dev/null; then
        print_info "Namespace $NAMESPACE already exists."
    else
        print_info "Creating namespace: $NAMESPACE..."
        kubectl create namespace "$NAMESPACE"
        print_info "Namespace created successfully!"
    fi
}

# Deploy to Kubernetes
deploy_to_k8s() {
    print_info "Deploying to Kubernetes..."
    
    # Apply all manifests
    print_info "Applying Kubernetes manifests..."
    kubectl apply -f ./k8s/namespace.yaml
    kubectl apply -f ./k8s/backend-deployment.yaml -n "$NAMESPACE"
    kubectl apply -f ./k8s/backend-service.yaml -n "$NAMESPACE"
    kubectl apply -f ./k8s/frontend-deployment.yaml -n "$NAMESPACE"
    kubectl apply -f ./k8s/frontend-service.yaml -n "$NAMESPACE"
    
    print_info "Waiting for deployments to be ready..."
    kubectl wait --for=condition=available --timeout=300s deployment/poker-backend -n "$NAMESPACE" || true
    kubectl wait --for=condition=available --timeout=300s deployment/poker-frontend -n "$NAMESPACE" || true
    
    print_info "Deployment completed!"
}

# Get service information
show_service_info() {
    print_info "Getting service information..."
    
    echo ""
    print_info "=== Service Status ==="
    kubectl get pods -n "$NAMESPACE"
    echo ""
    kubectl get services -n "$NAMESPACE"
    echo ""
    
    # Get LoadBalancer external IP
    EXTERNAL_IP=$(kubectl get service poker-frontend-service -n "$NAMESPACE" -o jsonpath='{.status.loadBalancer.ingress[0].ip}' 2>/dev/null || echo "pending")
    
    if [ "$EXTERNAL_IP" != "pending" ] && [ -n "$EXTERNAL_IP" ]; then
        print_info "Frontend is accessible at: http://$EXTERNAL_IP"
    else
        print_warn "External IP is still being provisioned. Run 'kubectl get service poker-frontend-service -n $NAMESPACE' to check status."
    fi
    
    echo ""
    print_info "To view logs:"
    echo "  Backend:  kubectl logs -f deployment/poker-backend -n $NAMESPACE"
    echo "  Frontend: kubectl logs -f deployment/poker-frontend -n $NAMESPACE"
}

# Main execution
main() {
    print_info "Starting deployment process..."
    echo ""
    
    # Validate inputs first
    validate_inputs
    echo ""
    
    # Check requirements
    check_requirements
    echo ""
    
    # Setup GCP project and APIs
    setup_gcp_project
    echo ""
    
    # Authenticate
    authenticate_gcp
    echo ""
    
    # Setup GKE cluster (create if needed)
    setup_gke_cluster
    echo ""
    
    # Build and push images
    build_and_push_images
    echo ""
    
    # Setup namespace
    setup_namespace
    echo ""
    
    # Deploy to Kubernetes
    deploy_to_k8s
    echo ""
    
    # Show service information
    show_service_info
    
    print_info "Deployment completed successfully!"
    echo ""
    print_info "Summary:"
    print_info "  Project ID: $PROJECT_ID"
    print_info "  Region: $REGION"
    print_info "  Cluster: $CLUSTER_NAME"
    print_info "  Namespace: $NAMESPACE"
    print_info "  Image Registry: $IMAGE_REGISTRY"
}

# Run main function
main
