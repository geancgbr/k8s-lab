# Lesson 3 — Pods, Labels and Annotations

## Concepts

- **Pod**: smallest unit in K8s. Contains 1+ containers sharing network and storage.
- **Labels**: key-value pairs to organize and select resources.
- **Annotations**: extra metadata (not used for selection, informational only).
- **Selectors**: filter resources by labels.

## Hands-on

### 1. Create the app pod

```bash
# Apply the manifest
kubectl apply -f pod.yaml

# Verify
kubectl get pods
kubectl describe pod k8s-lab-pod
```

### 2. Create the frontend pod

```bash
kubectl apply -f pod-frontend.yaml
kubectl get pods
```

### 3. Filter by labels (selectors)

```bash
# All pods with label app=k8s-lab
kubectl get pods -l app=k8s-lab

# Backend only
kubectl get pods -l tier=backend

# Frontend only
kubectl get pods -l tier=frontend

# Combination: app=k8s-lab AND tier=backend
kubectl get pods -l app=k8s-lab,tier=backend

# Show labels in columns
kubectl get pods --show-labels
```

### 4. Add/remove labels at runtime

```bash
# Add a label
kubectl label pod k8s-lab-pod version=v1

# Update an existing label
kubectl label pod k8s-lab-pod environment=staging --overwrite

# Remove a label (use "-" suffix)
kubectl label pod k8s-lab-pod version-

# Verify
kubectl get pods --show-labels
```

### 5. View annotations

```bash
# Annotations show up in describe
kubectl describe pod k8s-lab-pod | grep -A5 Annotations

# Add annotation via kubectl
kubectl annotate pod k8s-lab-pod release-notes="first version"
```

### 6. Multi-container pod (sidecar)

```bash
kubectl apply -f pod-multi-container.yaml

# See both containers running (READY 2/2)
kubectl get pods multi-container-pod

# Logs from the main container
kubectl logs multi-container-pod -c app

# Logs from the sidecar
kubectl logs multi-container-pod -c log-collector

# Shell into the sidecar
kubectl exec -it multi-container-pod -c log-collector -- sh
```

### 7. Test the app

```bash
kubectl port-forward pod/k8s-lab-pod 8080:8080

# Another terminal:
curl http://localhost:8080        # Pod info
curl http://localhost:8080/health  # Liveness
```

## Cleanup

```bash
kubectl delete -f pod.yaml
kubectl delete -f pod-frontend.yaml
kubectl delete -f pod-multi-container.yaml
```

---

**Previous:** [Lesson 2](../lesson-02-setup/README.md) | **Next:** [Lesson 4](../lesson-04-services/README.md)
