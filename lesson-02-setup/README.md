# Lesson 2 — Creating and running Kubernetes

## Goal
Spin up a local cluster with Minikube and do the first deploy.

## Step 1: Install Minikube

```bash
# macOS
brew install minikube

# Linux
curl -LO https://storage.googleapis.com/minikube/releases/latest/minikube-linux-amd64
sudo install minikube-linux-amd64 /usr/local/bin/minikube

# Windows (PowerShell as Admin)
choco install minikube
```

## Step 2: Start the cluster

```bash
# Create a cluster with 2 CPUs and 4GB RAM
minikube start --driver=docker --cpus=2 --memory=4096

# Verify it's up
kubectl get nodes
# Expected: STATUS = Ready
```

## Step 3: Dashboard

```bash
# Opens the Kubernetes web dashboard in the browser
minikube dashboard
```

## Step 4: First quick deploy

Before using our Go app, let's test with nginx:

```bash
# Create a deployment with nginx
kubectl create deployment nginx-test --image=nginx:alpine

# Verify
kubectl get pods
# Wait for STATUS to become Running

# Expose the port
kubectl expose deployment nginx-test --type=NodePort --port=80

# Open in browser
minikube service nginx-test
```

## Step 5: Build our Go app

```bash
# Point Docker to Minikube (IMPORTANT!)
eval $(minikube docker-env)

# Build the image
cd app
docker build -t k8s-lab-app:1.0 .

# Verify the image exists inside Minikube
docker images | grep k8s-lab
```

> ⚠️ **Always run `eval $(minikube docker-env)` before `docker build`**, otherwise the image stays in your local Docker and Minikube won't find it.
>
> 💡 The final image uses `alpine:3.19` (~5MB), much lighter than JVM-based images.

## Step 6: Deploy the app

```bash
# Create the pod with our app
kubectl run k8s-lab --image=k8s-lab-app:1.0 --image-pull-policy=Never --port=8080

# Verify
kubectl get pods

# Access via port-forward
kubectl port-forward pod/k8s-lab 8080:8080

# In another terminal:
curl http://localhost:8080
```

## Step 7: Cleanup

```bash
kubectl delete pod k8s-lab
kubectl delete deployment nginx-test
kubectl delete service nginx-test
```

## Useful commands

```bash
kubectl get all                  # List all resources
kubectl describe pod <name>      # Pod details
kubectl logs <pod-name>          # Container logs
kubectl exec -it <pod> -- sh     # Shell into the pod
minikube stop                    # Stop the cluster
minikube start                   # Restart the cluster
```

---

**Previous:** [Lesson 1](../lesson-01-intro/README.md) | **Next:** [Lesson 3](../lesson-03-pods/README.md)
