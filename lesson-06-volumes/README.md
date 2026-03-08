# Lesson 6 — Data Storage with Volumes

## Concepts

Containers are **ephemeral** — when they die, everything is lost. Volumes solve this.

| Type | Persists after pod deletion? | Use case |
|------|------------------------------|----------|
| **emptyDir** | ❌ No | Cache, sharing data between containers in the same pod |
| **hostPath** | ✅ On the node | Dev/testing (NOT for production) |
| **PersistentVolume (PV)** | ✅ Yes | Production — admin provisions the storage |
| **PersistentVolumeClaim (PVC)** | — | Dev "requests" storage from the cluster via PVC |

### PV/PVC Flow

```
Admin creates PV (1Gi) ──→ Dev creates PVC (500Mi) ──→ K8s binds them ──→ Pod mounts the PVC
```

## Hands-on

### 1. emptyDir (temporary volume)

```bash
kubectl apply -f pod-emptydir.yaml

# Write data
kubectl port-forward pod/app-emptydir 8080:8080
curl -X POST http://localhost:8080/data -d "Note 1"
curl -X POST http://localhost:8080/data -d "Note 2"

# Read data
curl http://localhost:8080/data
# Expected: Note 1 \n Note 2

# Delete the pod — data is gone!
kubectl delete pod app-emptydir
kubectl apply -f pod-emptydir.yaml
kubectl port-forward pod/app-emptydir 8080:8080
curl http://localhost:8080/data
# Expected: file not found (data lost)
```

### 2. PersistentVolume + PVC (persistent volume)

```bash
# Create PV and PVC
kubectl apply -f pv-pvc.yaml

# Verify binding
kubectl get pv
kubectl get pvc
# STATUS should be "Bound"

# Create pod with PVC
kubectl apply -f pod-with-pvc.yaml

# Write data
kubectl port-forward pod/app-with-pvc 8080:8080
curl -X POST http://localhost:8080/data -d "Persistent data 1"
curl http://localhost:8080/data

# Now delete the pod
kubectl delete pod app-with-pvc

# Recreate it
kubectl apply -f pod-with-pvc.yaml
kubectl port-forward pod/app-with-pvc 8080:8080
curl http://localhost:8080/data
# ✅ Data is still there!
```

### 3. Inspect volumes

```bash
# PV details
kubectl describe pv lab-pv

# PVC details
kubectl describe pvc lab-pvc

# See where data is stored on the node (Minikube)
minikube ssh
ls /tmp/k8s-lab-data/
cat /tmp/k8s-lab-data/notes.txt
```

## Cleanup

```bash
kubectl delete -f pod-with-pvc.yaml
kubectl delete -f pod-emptydir.yaml
kubectl delete -f pv-pvc.yaml
```

---

**Previous:** [Lesson 5](../lesson-05-deployments/README.md) | **Next:** [Lesson 7](../lesson-07-probes/README.md)
