# Initial baseline

## Application

- Application: Online Boutique
- Original repository: https://github.com/GoogleCloudPlatform/microservices-demo
- Upstream commit: 5f4ccc7d1c4312c72e97cba777c4f6a586026e59
- Local working branch: kiratech-challenge

## Local environment

- Kubernetes cluster: kind-kiratech-l2
- Namespace used for the initial deployment: boutique-dev
- Deployment source: release/kubernetes-manifests.yaml

## Checks performed

- The Kubernetes node reported Ready.
- The application Pods reached 1/1 Running.
- The frontend was opened locally using kubectl port-forward.
- Changing the currency in the website updated the displayed prices.
- The currency Service had a ready Pod endpoint on port 7000.
- Currency service logs showed successful conversion requests.

## Scope of this baseline

This is the original upstream demo deployment. Challenge-specific
configuration, automation, security review, documentation and demo
scenarios are still to be completed.

## Frontend image and rollback exercise

1. Built the frontend image locally:

   docker build -t boutique-frontend:study ./src/frontend

2. Loaded the image into the local kind cluster:

   kind load docker-image boutique-frontend:study --name kiratech-l2

3. Updated the frontend Deployment to use the local image:

   kubectl set image deployment/frontend server=boutique-frontend:study -n boutique-dev

4. Checked that the rollout completed:

   kubectl rollout status deployment/frontend -n boutique-dev

5. Verified the frontend Pod was ready and the website worked.
   The port-forward had to be restarted after the Pod was replaced.

6. Inspected the Deployment rollout history and confirmed revision 1
   used the original frontend:v0.10.4 image.

7. Rolled back to the previous revision:

   kubectl rollout undo deployment/frontend -n boutique-dev

8. Confirmed the rollout completed, the Deployment used the original
   image, and the website and currency selection worked again.

## Observation
The rollback command warned that it did not update the
last-applied-configuration annotation used by kubectl apply. The image
update and rollback were made directly in the cluster; the repository
manifest was not changed.

## Dev and prod overlays

Created two Kustomize overlays using the upstream Kustomize configuration:

- challenge/overlays/dev: targets the boutique-dev namespace.
- challenge/overlays/prod: targets the boutique-prod namespace.

Both environments run on the same local kind cluster. They are logically
separated by namespace and share the same node and its resources.

The dev overlay was compared with the existing deployment and applied.
The prod overlay was applied after creating the boutique-prod namespace.
Both shops were opened locally, and currency conversion was checked.

## Prod startup observation

During prod startup, the email and recommendation containers each
restarted five times following liveness probe timeouts. Both Pods later
reported 1/1 Running, and their restart counts remained stable during
two checks.

Previous email container logs showed that the service was listening on
port 8080, without an application error explaining the timeouts.
The underlying cause was not confirmed.

The cluster's Metrics API was unavailable, so actual CPU and memory
usage could not be checked with kubectl top. Node resource requests and
limits were inspected; these figures do not show historical usage.

## Frontend application metric

Added the frontend_home_requests_total counter to the frontend.
It counts GET and HEAD requests to the home page and is exposed at
the /metrics endpoint in Prometheus-compatible text format.

Built the boutique-frontend:metrics-v1 image, loaded it into the local
kind cluster, and deployed it to boutique-dev. The /metrics endpoint
was reachable, and the counter increased from 26 to 53 while the
application was active.

The load generator can also increase the count. The counter is local
to each frontend process and resets when that process restarts.
No metrics collection or historical storage has been configured.

The dev overlay selects the locally built image. Another user must
build and load the image into their cluster before deploying it.
The prod overlay still uses the upstream frontend image.

## Frontend ServiceAccount check

The dev frontend uses the dedicated `frontend` ServiceAccount.

The original Pod mounted a ServiceAccount credential volume. A patch
in the dev Kustomize overlay sets automountServiceAccountToken to false
for the frontend Deployment.

After the change, the new frontend Pod reported the setting as false,
the usual ServiceAccount credential mount was absent, and the shop,
currency selection, and metrics endpoint worked during our checks.

Using kubectl auth can-i with ServiceAccount impersonation, we checked
that the dev frontend identity was not authorized to get individual
Pods or Secrets in boutique-dev. The permission listing still showed
other permissions, including API discovery and self-review operations.

These checks do not prove the application never needs Kubernetes API
access, or describe every permission the identity might have. The prod
overlay has not received this token-mount change.

## Cluster restart observation

The kind node was stopped and started while considering a clean-cluster
rehearsal. After startup, the node reported Ready.

All dev and prod Pods were observed as 1/1 Running, but several had
non-zero restart counts. Prod emailservice events showed readiness and
liveness probe timeouts followed by liveness-triggered restarts. Its
restart count remained at 29 during two checks.

Prod recommendationservice was ready with 30 restarts; its previous
container logs showed startup and a listening port, but did not explain
the termination. No Pod events were available at the time of inspection.

The node's current MemoryPressure, DiskPressure, and PIDPressure
conditions were False. These current conditions do not establish the
cause of the earlier probe timeouts.

After the restart, the dev Redis Secret still existed, Traefik was
running, the shop and cart worked, and Prometheus reported the frontend
target UP with a queryable metric.