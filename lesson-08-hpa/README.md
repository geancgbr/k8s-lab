# Lesson 8 — Autoscaling with HPA

## Concepts

The **HPA (Horizontal Pod Autoscaler)** monitors metrics (CPU, memory) and automatically adjusts the number of replicas.

```
CPU < 50% ──→ Reduce pods (scale down)
CPU > 50% ──→ Create pods (scale up)
```

### Prerequisite: Metrics Server
HPA needs the **metrics-server** to collect pod metrics.

### HPA Formula
```
desiredReplicas = ceil( currentReplicas × (currentMetricValue / desiredMetricValue) )

Example: 2 pods at 80% CPU, target 50%
  = ceil(2 × (80/50)) = ceil(3.2) = 4 pods
```

## Hands-on

### 1. Enable metrics-server

```bash
# On Minikube, it's an addon
minikube addons enable metrics-server

# Wait ~1 minute and verify
kubectl top nodes
kubectl top pods
# If you get an error, wait a bit longer
```

### 2. Deploy the app

```bash
kubectl apply -f deployment-hpa.yaml

# Verify — should have 1 pod
kubectl get pods -l app=k8s-lab-hpa
```

### 3. Create the HPA

```bash
kubectl apply -f hpa.yaml

# Verify
kubectl get hpa
# TARGETS will show <unknown>/50% until metrics-server collects data (~1min)
# Then it shows something like 0%/50%

# Watch
kubectl get hpa -w
```

### 4. Load test

```bash
# Terminal 1: Watch the HPA
kubectl get hpa -w

# Terminal 2: Watch the pods
kubectl get pods -l app=k8s-lab-hpa -w

# Terminal 3: Generate load
chmod +x load-test.sh
./load-test.sh

# Or manually:
kubectl run load-test --image=busybox:1.36 --rm -it -- sh
# Inside the pod:
while true; do wget -q -O- http://k8s-lab-hpa-svc/stress?duration=2000; done
```

### 5. Observe autoscaling

```bash
# In the HPA -w terminal, you'll see:
# TARGETS going up (e.g., 120%/50%)
# REPLICAS increasing (1 → 2 → 4 → ...)

# Describe HPA events
kubectl describe hpa k8s-lab-hpa
# Events show: "New size: 4; reason: cpu resource utilization above target"
```

### 6. Stop the load and observe scale-down

```bash
# Stop the load-test (Ctrl+C)

# Wait ~5 minutes (default cooldown)
kubectl get hpa -w
# TARGETS will drop and REPLICAS goes back to 1

# Scale-down is slower by design (prevents flapping)
```

### 7. HPA via kubectl (alternative to YAML)

```bash
# Create HPA directly from the command line
kubectl autoscale deployment k8s-lab-hpa --cpu-percent=50 --min=1 --max=10
```

## Production tips

- Always define `resources.requests` on containers (HPA won't work without it)
- `maxReplicas` should account for cluster resources
- Scale-down takes ~5min by default (stabilizationWindow)
- Combine with **Cluster Autoscaler** to scale nodes as well

## Cleanup

```bash
kubectl delete -f .
minikube addons disable metrics-server
```

---

**Previous:** [Lesson 7](../lesson-07-probes/README.md) | **Home:** [README](../README.md)
