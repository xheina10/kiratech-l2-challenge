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