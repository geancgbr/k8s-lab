# Lesson 4 — Services and ConfigMap

## Concepts

### Service
Pods are ephemeral (IP changes every time they restart). A **Service** provides a stable address to access a group of pods.

| Type | Access | Use case |
|------|--------|----------|
| **ClusterIP** | Inside the cluster only | Microservice-to-microservice communication |
| **NodePort** | Node IP + port (30000-32767) | Local dev/testing |
| **LoadBalancer** | Public external IP | Production on cloud |

### ConfigMap
Externalizes configuration (env vars, config files) outside the Docker image. Allows changing behavior without rebuilding.

## Hands-on

### 1. Create ConfigMap and pod

```bash
# Create the ConfigMap
kubectl apply -f configmap.yaml

# Verify
kubectl get configmap app-config
kubectl describe configmap app-config

# Create the pod that consumes the ConfigMap
kubectl apply -f pod-with-config.yaml

# Test: the /env endpoint shows APP_* variables
kubectl port-forward pod/app-with-config 8080:8080
curl http://localhost:8080/env
# Expected: APP_NAME=k8s-lab-configmap, APP_VERSION=2.0.0, etc.
```

### 2. Test ClusterIP

```bash
kubectl apply -f service-clusterip.yaml

# View the Service
kubectl get svc k8s-lab-clusterip

# Test from inside the cluster (via temporary pod)
kubectl run curl-test --image=curlimages/curl --rm -it -- curl http://k8s-lab-clusterip/
# Will show info from the responding pod
```

### 3. Test NodePort

```bash
kubectl apply -f service-nodeport.yaml
kubectl get svc k8s-lab-nodeport

# Access via Minikube
minikube service k8s-lab-nodeport
# Or manually: curl http://$(minikube ip):30080
```

### 4. Test LoadBalancer

```bash
kubectl apply -f service-loadbalancer.yaml

# On Minikube, you need the tunnel running
# Separate terminal:
minikube tunnel

# Now EXTERNAL-IP will show up
kubectl get svc k8s-lab-lb
curl http://<EXTERNAL-IP>/
```

### 5. Update ConfigMap at runtime

```bash
# Edit directly
kubectl edit configmap app-config
# Change APP_VERSION to 3.0.0 and save

# Pod needs to be recreated to pick up the change (envFrom is not hot-reload)
kubectl delete pod app-with-config
kubectl apply -f pod-with-config.yaml

# Verify
kubectl port-forward pod/app-with-config 8080:8080
curl http://localhost:8080/env
```

## Cleanup

```bash
kubectl delete -f .
```

---

**Previous:** [Lesson 3](../lesson-03-pods/README.md) | **Next:** [Lesson 5](../lesson-05-deployments/README.md)
