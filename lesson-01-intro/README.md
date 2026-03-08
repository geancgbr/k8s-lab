# Lesson 1 — What is Kubernetes

## Core Concepts

### Cluster
A set of machines (nodes) running containers managed by Kubernetes.

```
┌─────────────────────────────────────────────────┐
│                   CLUSTER                        │
│                                                  │
│  ┌──────────────────┐   ┌────────────────────┐  │
│  │   Control Plane   │   │    Worker Node 1   │  │
│  │                    │   │                    │  │
│  │  • API Server      │   │  ┌──────────────┐ │  │
│  │  • etcd            │   │  │   Pod         │ │  │
│  │  • Scheduler       │──▶│  │  ┌─────────┐ │ │  │
│  │  • Controller Mgr  │   │  │  │Container│ │ │  │
│  │                    │   │  │  └─────────┘ │ │  │
│  └──────────────────┘   │  └──────────────┘ │  │
│                          │                    │  │
│                          │  ┌──────────────┐ │  │
│                          │  │   Pod         │ │  │
│                          │  │  ┌─────────┐ │ │  │
│                          │  │  │Container│ │ │  │
│                          │  │  └─────────┘ │ │  │
│                          │  └──────────────┘ │  │
│                          └────────────────────┘  │
└─────────────────────────────────────────────────┘
```

### Control Plane Components

| Component | Role |
|-----------|------|
| **API Server** | Entry point for all commands (`kubectl` talks to it) |
| **etcd** | Key-value store that holds the cluster state |
| **Scheduler** | Decides which node each pod runs on |
| **Controller Manager** | Ensures desired state == actual state |

### Worker Node Components

| Component | Role |
|-----------|------|
| **kubelet** | Agent running on each node, manages local pods |
| **kube-proxy** | Manages network rules for pod-to-pod communication |
| **Container Runtime** | Runs the containers (containerd, no longer Docker daemon) |

### Object Hierarchy

```
Cluster
  └── Node
        └── Pod
              └── Container
```

- **Pod** = smallest deployable unit. Can have 1+ containers sharing network and storage.
- **Container** = isolated process running an image (e.g., your Go app).

## Commands to explore

```bash
# List cluster nodes
kubectl get nodes

# Detailed cluster info
kubectl cluster-info

# List all namespaces
kubectl get namespaces

# List system pods (control plane)
kubectl get pods -n kube-system
```

> 💡 **Note:** Minikube runs control plane and worker on the same node. In production, they run on separate machines.

---

**Next:** [Lesson 2 — Creating and running Kubernetes](../lesson-02-setup/README.md)
