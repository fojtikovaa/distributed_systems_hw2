#!/bin/bash

# Cleanup script for Poker App from Google Kubernetes Engine (GKE)
# This script removes all Kubernetes resources and optionally Docker images
#
# Usage: ./cleanup.sh
# Required environment variables: GCP_PROJECT_ID

set -e  # Exit on error

# Configuration - Auto-generated to match deploy.sh
PROJECT_ID="mimetic-union-485913-k5"
ZONE="us-central1-a"
CLUSTER_NAME="poker-cluster"
IMAGE_REGISTRY="gcr.io"
NAMESPACE="poker-app"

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
        echo "Usage: export GCP_PROJECT_ID=your-project-id && ./cleanup.sh"
        exit 1
    fi
    
    print_info "Input validation passed!"
    print_info "Project ID: $PROJECT_ID"
}

# Confirm deletion
confirm_deletion() {
    print_warn "This will delete all resources in namespace: $NAMESPACE"
    print_warn "Are you sure you want to continue? (yes/no)"
    read -r response
    if [ "$response" != "yes" ]; then
        print_info "Cleanup cancelled."
        exit 0
    fi
}

# Delete Kubernetes resources
delete_k8s_resources() {
    print_info "Deleting Kubernetes resources..."
    
    # Check if namespace exists
    if ! kubectl get namespace "$NAMESPACE" >/dev/null 2>&1; then
        print_warn "Namespace $NAMESPACE does not exist. Skipping Kubernetes cleanup."
        return
    fi
    
    # Delete all resources in namespace
    print_info "Deleting all resources in namespace: $NAMESPACE"
    kubectl delete all --all -n "$NAMESPACE" --ignore-not-found=true
    
    # Delete namespace
    print_info "Deleting namespace: $NAMESPACE"
    kubectl delete namespace "$NAMESPACE" --ignore-not-found=true
    
    print_info "Kubernetes resources deleted!"
}

# Delete Docker images (optional)
delete_docker_images() {
    print_warn "Do you want to delete Docker images from $IMAGE_REGISTRY? (yes/no)"
    read -r response
    if [ "$response" != "yes" ]; then
        print_info "Skipping Docker image deletion."
        return
    fi
    
    print_info "Deleting Docker images..."
    
    # Authenticate with GCP
    gcloud auth configure-docker "$IMAGE_REGISTRY" --quiet
    
    # Delete backend image
    BACKEND_IMAGE="$IMAGE_REGISTRY/$PROJECT_ID/poker-backend:latest"
    print_info "Deleting backend image: $BACKEND_IMAGE"
    gcloud container images delete "$BACKEND_IMAGE" --quiet --force-delete-tags || print_warn "Failed to delete backend image"
    
    # Delete frontend image
    FRONTEND_IMAGE="$IMAGE_REGISTRY/$PROJECT_ID/poker-frontend:latest"
    print_info "Deleting frontend image: $FRONTEND_IMAGE"
    gcloud container images delete "$FRONTEND_IMAGE" --quiet --force-delete-tags || print_warn "Failed to delete frontend image"
    
    print_info "Docker images deleted!"
}

# Delete GKE cluster (optional)
delete_cluster() {
    print_warn "Do you want to delete the GKE cluster '$CLUSTER_NAME'? (yes/no)"
    read -r response
    if [ "$response" != "yes" ]; then
        print_info "Skipping cluster deletion."
        return
    fi
    
    print_info "Deleting GKE cluster: $CLUSTER_NAME..."
    gcloud container clusters delete "$CLUSTER_NAME" \
        --zone="$ZONE" --project="$PROJECT_ID" --quiet || print_warn "Failed to delete cluster"
    
    print_info "Cleaning up orphaned disks..."
    DISKS=$(gcloud compute disks list --project="$PROJECT_ID" \
        --filter="name~'gke-poker-cluster' AND -users:*" \
        --format="value(name,zone)" 2>/dev/null)
    
    if [ -n "$DISKS" ]; then
        echo "$DISKS" | while read -r DISK_NAME DISK_ZONE; do
            print_info "Deleting orphaned disk: $DISK_NAME"
            gcloud compute disks delete "$DISK_NAME" \
                --zone="$DISK_ZONE" --project="$PROJECT_ID" --quiet || true
        done
    else
        print_info "No orphaned disks found."
    fi
    
    print_info "Cluster cleanup done!"
}

# Main execution
main() {
    print_info "Starting cleanup process..."
    echo ""
    
    # Validate inputs first
    validate_inputs
    echo ""
    
    confirm_deletion
    echo ""
    
    delete_k8s_resources
    echo ""
    
    delete_docker_images
    echo ""
    
    delete_cluster
    
    print_info "Cleanup completed!"
    echo ""
    print_info "Summary:"
    print_info "  Project ID: $PROJECT_ID"
    print_info "  Namespace: $NAMESPACE"
    print_info "  Image Registry: $IMAGE_REGISTRY"
}

# Run main function
main
