# Lesson 7 — Availability and Reliability with Probes

## Concepts

Probes are **health checks** that Kubernetes performs on containers.

| Probe | Question | On failure |
|-------|----------|------------|
| **Liveness** | "Is it alive?" | Restarts the container |
| **Readiness** | "Is it ready?" | Removes from Service (stops receiving traffic) |
| **Startup** | "Has it initialized?" | Blocks liveness/readiness until it passes |

### Check types

```yaml
# HTTP GET (most common for APIs)
httpGet:
  path: /health
  port: 8080

# TCP Socket (e.g., database)
tcpSocket:
  port: 3306

# Exec (runs a command)
exec:
  command: ["cat", "/tmp/healthy"]
```

## Hands-on

### 1. Deploy with probes

```bash
kubectl apply -f deployment-probes.yaml

# Watch the pods
kubectl get pods -w

# Check events (probes passing)
kubectl describe pod -l app=k8s-lab-probes
```

### 2. Test readiness (simulate a pod not ready)

```bash
# Port-forward to a specific pod
kubectl port-forward deployment/k8s-lab-probes 8080:8080

# Toggle readiness to false
curl -X POST http://localhost:8080/ready/toggle
# Response: "Readiness: false"

# Watch the pod leaving READY state (0/1)
kubectl get pods -w

# The Service stops routing traffic to this pod
kubectl describe endpoints k8s-lab-probes-svc
# This pod's IP disappears from the endpoints list

# Toggle readiness back
curl -X POST http://localhost:8080/ready/toggle
# Pod becomes READY again (1/1) and Service routes to it again
```

### 3. Test liveness (simulate a crash)

```bash
# Enter the container and kill the health check
kubectl exec -it <pod-name> -- sh
# Inside the container:
# Change something that makes /health fail, or simply observe:

# Outside the container — watch RESTARTS increasing
kubectl get pods -w
# After 3 failures (failureThreshold), the container restarts
```

### 4. Observe events

```bash
# View probe events
kubectl get events --sort-by='.lastTimestamp' | grep -i probe

# Full details
kubectl describe pod <pod-name> | grep -A10 "Events:"
```

## Decision diagram

```
App starting?
  │
  ├─ Startup probe (if configured)
  │    ├── Passed ──→ Starts liveness + readiness
  │    └── Failed (N times) ──→ Restarts container
  │
  ├─ Liveness probe (every X seconds)
  │    ├── 200 OK ──→ All good
  │    └── Failed (N times) ──→ Restarts container
  │
  └─ Readiness probe (every X seconds)
       ├── 200 OK ──→ Receives traffic from Service
       └── Failed ──→ Removed from Service (no traffic)
```

## Cleanup

```bash
kubectl delete -f deployment-probes.yaml
```

---

**Previous:** [Lesson 6](../lesson-06-volumes/README.md) | **Next:** [Lesson 8](../lesson-08-hpa/README.md)
