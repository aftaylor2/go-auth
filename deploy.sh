#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
K8S_DIR="$SCRIPT_DIR/k8s"
NAMESPACE="go-auth"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log_info() { echo -e "${GREEN}[INFO]${NC} $1"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_error() { echo -e "${RED}[ERROR]${NC} $1"; }

usage() {
    echo "Usage: $0 [command]"
    echo ""
    echo "Commands:"
    echo "  apply       Apply all Kubernetes manifests (default)"
    echo "  delete      Delete all resources"
    echo "  status      Show deployment status"
    echo "  logs        Show application logs"
    echo "  restart     Restart the deployment"
    echo ""
    exit 1
}

check_kubectl() {
    if ! command -v kubectl &> /dev/null; then
        log_error "kubectl is not installed"
        exit 1
    fi
}

apply() {
    log_info "Creating namespace..."
    kubectl apply -f "$K8S_DIR/namespace.yaml"

    log_info "Applying ConfigMap and Secrets..."
    kubectl apply -f "$K8S_DIR/configmap.yaml"
    kubectl apply -f "$K8S_DIR/secret.yaml"

    log_info "Applying Deployment and Service..."
    kubectl apply -f "$K8S_DIR/deployment.yaml"
    kubectl apply -f "$K8S_DIR/service.yaml"

    log_info "Applying Ingress..."
    kubectl apply -f "$K8S_DIR/ingress.yaml"

    log_info "Applying HPA and PDB..."
    kubectl apply -f "$K8S_DIR/hpa.yaml"
    kubectl apply -f "$K8S_DIR/pdb.yaml"

    log_info "Applying CronJob..."
    kubectl apply -f "$K8S_DIR/db-cron.yaml"

    log_info "Waiting for deployment rollout..."
    kubectl rollout status deployment/go-auth -n "$NAMESPACE" --timeout=120s

    log_info "Deployment complete!"
    status
}

delete() {
    log_warn "Deleting all go-auth resources..."
    read -p "Are you sure? (y/N) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        kubectl delete -f "$K8S_DIR/" --ignore-not-found
        log_info "Resources deleted"
    else
        log_info "Cancelled"
    fi
}

status() {
    echo ""
    log_info "Deployment Status:"
    kubectl get deployments -n "$NAMESPACE" -o wide 2>/dev/null || log_warn "No deployments found"
    
    echo ""
    log_info "Pods:"
    kubectl get pods -n "$NAMESPACE" -o wide 2>/dev/null || log_warn "No pods found"
    
    echo ""
    log_info "Services:"
    kubectl get services -n "$NAMESPACE" -o wide 2>/dev/null || log_warn "No services found"
    
    echo ""
    log_info "CronJobs:"
    kubectl get cronjobs -n "$NAMESPACE" -o wide 2>/dev/null || log_warn "No cronjobs found"
}

logs() {
    log_info "Fetching logs from go-auth pods..."
    kubectl logs -n "$NAMESPACE" -l app=go-auth --tail=100 -f
}

restart() {
    log_info "Restarting deployment..."
    kubectl rollout restart deployment/go-auth -n "$NAMESPACE"
    kubectl rollout status deployment/go-auth -n "$NAMESPACE" --timeout=120s
    log_info "Restart complete!"
}

check_kubectl

COMMAND="${1:-apply}"

case "$COMMAND" in
    apply)
        apply
        ;;
    delete)
        delete
        ;;
    status)
        status
        ;;
    logs)
        logs
        ;;
    restart)
        restart
        ;;
    *)
        usage
        ;;
esac
