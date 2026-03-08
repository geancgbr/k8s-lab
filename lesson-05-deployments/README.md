# Lesson 5 — Scaling with ReplicaSets and Deployments

## Concepts

### ReplicaSet
Ensures that X replicas of a pod are always running. If a pod dies, the RS creates another.

### Deployment
Layer above ReplicaSet. Adds **rolling updates** and **rollback**. In practice, you almost never create a ReplicaSet directly — you use a Deployment.

```
Deployment
  └── ReplicaSet (v1)
        ├── Pod 1
        ├── Pod 2
        └── Pod 3
```

## Hands-on

### 1. ReplicaSet (to understand the concept)

```bash
kubectl apply -f replicaset.yaml

# 3 pods created
kubectl get pods -l managed-by=replicaset

# Delete a pod — the RS recreates it automatically
kubectl delete pod <pod-name>
kubectl get pods -l managed-by=replicaset
# Back to 3!

# Cleanup
kubectl delete -f replicaset.yaml
```

### 2. Deployment (what you use in practice)

```bash
# Create ConfigMap (if it doesn't exist from lesson 4)
kubectl apply -f ../lesson-04-services/configmap.yaml

# Create Deployment + Service
kubectl apply -f deployment.yaml
kubectl apply -f service.yaml

# Verify
kubectl get deployments
kubectl get replicasets
kubectl get pods

# Test
minikube service k8s-lab-service
```

### 3. Scale manually

```bash
# Scale up to 5 replicas
kubectl scale deployment k8s-lab-deploy --replicas=5
kubectl get pods -w   # -w = watch in real time

# Scale down to 2
kubectl scale deployment k8s-lab-deploy --replicas=2
kubectl get pods -w
```

### 4. Rolling Update

```bash
# Rebuild the image with a new tag
# (first change something in the code, or just change the tag)
docker build -t k8s-lab-app:2.0 ../app/

# Update the image in the Deployment
kubectl set image deployment/k8s-lab-deploy app=k8s-lab-app:2.0

# Watch the rollout
kubectl rollout status deployment/k8s-lab-deploy

# See the ReplicaSets (old and new)
kubectl get replicasets
```

### 5. Rollback

```bash
# View revision history
kubectl rollout history deployment/k8s-lab-deploy

# Roll back to previous version
kubectl rollout undo deployment/k8s-lab-deploy

# Or roll back to a specific revision
kubectl rollout undo deployment/k8s-lab-deploy --to-revision=1

# Confirm
kubectl rollout status deployment/k8s-lab-deploy
```

### 6. Pause/Resume (gradual deploy)

```bash
# Pause the rollout
kubectl rollout pause deployment/k8s-lab-deploy

# Make changes (not applied yet)
kubectl set image deployment/k8s-lab-deploy app=k8s-lab-app:2.0

# Resume when ready
kubectl rollout resume deployment/k8s-lab-deploy
```

## Cleanup

```bash
kubectl delete -f .
```

---

**Previous:** [Lesson 4](../lesson-04-services/README.md) | **Next:** [Lesson 6](../lesson-06-volumes/README.md)
