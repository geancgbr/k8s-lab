# 🚀 Kubernetes Lab — Hands-on Workshop

A hands-on lab covering Kubernetes fundamentals, from zero to autoscaling.
Each lesson has its own YAML manifests and step-by-step instructions.

## 📋 Prerequisites

| Tool | Min Version | Install |
|------|-------------|---------|
| Docker | 24+ | [docker.com](https://docs.docker.com/get-docker/) |
| Minikube | 1.32+ | [minikube.sigs.k8s.io](https://minikube.sigs.k8s.io/docs/start/) |
| kubectl | 1.28+ | [kubernetes.io](https://kubernetes.io/docs/tasks/tools/) |
| Go | 1.22+ | [go.dev](https://go.dev/dl/) |
| GoLand | 2024.1+ | [jetbrains.com](https://www.jetbrains.com/go/) |

## 📁 Project Structure

```
k8s-lab/
├── app/                            # Go app (sample API)
│   ├── main.go                     # Source code
│   ├── go.mod                      # Dependencies
│   └── Dockerfile                  # Docker image
├── lesson-01-intro/                # What is Kubernetes
├── lesson-02-setup/                # Creating and running Kubernetes
├── lesson-03-pods/                 # Pods, Labels and Annotations
├── lesson-04-services/             # Services and ConfigMap
├── lesson-05-deployments/          # ReplicaSets and Deployments
├── lesson-06-volumes/              # Data storage with Volumes
├── lesson-07-probes/               # Liveness and Readiness Probes
├── lesson-08-hpa/                  # Horizontal Pod Autoscaler
└── README.md
```

## 🏗️ Sample App

A simple REST API built with **Go + gorilla/mux**, used throughout the lessons to demonstrate each K8s concept.

### Endpoints

| Method | Route | Description |
|--------|-------|-------------|
| GET | `/` | Pod info (hostname, IP) |
| GET | `/health` | Liveness check |
| GET | `/ready` | Readiness check |
| POST | `/ready/toggle` | Toggle readiness state |
| GET | `/stress` | Simulates CPU load (for HPA) |
| GET | `/env` | Shows APP_* environment variables |
| GET | `/data` | Reads file from volume |
| POST | `/data` | Writes to volume |

### Build & Run locally

```bash
cd app
go run main.go
# http://localhost:8080
```

### Build Docker image

```bash
cd app
docker build -t k8s-lab-app:1.0 .
```

> **With Minikube:** run `eval $(minikube docker-env)` before building so the image is available inside the cluster.

---

## 📚 Lesson Index

### [Lesson 1 — What is Kubernetes](lesson-01-intro/README.md)
Core concepts: cluster, control plane, nodes, pods, containers.

### [Lesson 2 — Creating and running Kubernetes](lesson-02-setup/README.md)
Minikube setup, first `kubectl` commands, dashboard.

### [Lesson 3 — Pods, Labels and Annotations](lesson-03-pods/README.md)
Create pods via YAML, use labels and annotations, filter with selectors.

### [Lesson 4 — Services and ConfigMap](lesson-04-services/README.md)
Expose pods with ClusterIP/NodePort/LoadBalancer, externalize config with ConfigMap.

### [Lesson 5 — Scaling with ReplicaSets and Deployments](lesson-05-deployments/README.md)
Ensure replicas, rolling updates, rollback.

### [Lesson 6 — Data storage with Volumes](lesson-06-volumes/README.md)
emptyDir, hostPath, PersistentVolume and PersistentVolumeClaim.

### [Lesson 7 — Availability and reliability with Probes](lesson-07-probes/README.md)
Liveness, Readiness and Startup probes.

### [Lesson 8 — Autoscaling with HPA](lesson-08-hpa/README.md)
Horizontal Pod Autoscaler, metrics-server, load testing.

---

## 🎯 How to use this lab

```bash
# 1. Start the cluster
minikube start --driver=docker

# 2. Point Docker to Minikube
eval $(minikube docker-env)

# 3. Build the app
cd app && docker build -t k8s-lab-app:1.0 . && cd ..

# 4. Follow the lessons in order
cd lesson-01-intro
# ... read the README and apply the manifests
```

## 🧹 Cleanup

```bash
# Remove all created resources
kubectl delete all --all

# Stop the cluster
minikube stop

# Delete the cluster entirely
minikube delete
```

---

**Built with ☕ to learn Kubernetes hands-on.**
