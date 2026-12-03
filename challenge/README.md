# Kiratech L2 Cloud Native Challenge

## Application choice

This project uses Google Cloud's Online Boutique, an open-source demo
shop composed of multiple services. I chose it because its frontend,
internal services, Redis dependency, and Kubernetes configuration make
it suitable for demonstrating deployment, networking, observability,
troubleshooting, and rollback.

Original repository:
https://github.com/GoogleCloudPlatform/microservices-demo

Upstream starting commit:
`5f4ccc7d1c4312c72e97cba777c4f6a586026e59`

## Scope

The project starts from the upstream application and adds:

- Dev and prod Kustomize overlays.
- A frontend home-page request counter and `/metrics` endpoint in dev.
- A dev Ingress using Traefik.
- A dev frontend ServiceAccount token-mount restriction.
- A CI workflow, operational notes, a runbook, an architecture draft,
  a Krateo assessment, and an AI-use record.

Dev and prod are simulated namespaces on one local kind cluster. The
prod overlay currently uses the upstream frontend and has no Ingress.
The dev image is built and loaded locally; it is not published to a
registry.

## Verification status

The application was deployed and checked locally. A separate kind
cluster was used to rehearse the dev and prod deployments.

In that rehearsal cluster, the dev shop worked through Traefik, Redis
authentication was checked, and Prometheus collected the frontend
metric. The prod shop was checked through a direct port-forward.

The rehearsal was performed in stages, with the cluster stopped and
restarted between checks. The dev load generator was temporarily
scaled to zero to reduce resource use. A complete uninterrupted setup
from a new cluster has not yet been rehearsed.

Argo CD Core automatic synchronization and ConfigMap self-healing
were tested in the local rehearsal cluster. See the GitOps section
below for details and limitations.

## Documentation

- [Architecture](architecture.md)
- [Operations runbook](runbook.md)
- [Krateo assessment](krateo-assessment.md)
- [AI usage](ai-usage.md)
- [Initial baseline and checks](baseline.md)
- [Technical demo checklist](demo.md)

## Prerequisites

- Docker with Linux containers enabled.
- A local kind cluster and the `kind` command.
- `kubectl` configured to communicate with that cluster.
- Helm and internet access to obtain the Traefik chart and images.
- Git to obtain the repository.

In the local kind rehearsal, the dev frontend-external Service was
changed to ClusterIP through the dev overlay. Traefik was configured
to publish its internal Service IP in the Ingress status. After Argo
CD synchronized the change, the Application reported Synced and
Healthy.

The published Ingress address is internal to the cluster. Local
browser access still uses a Traefik port-forward; this configuration
does not provide a public endpoint.

The Redis Secret and locally built frontend image must exist before
deployment. Monitoring and Traefik are installed separately from
the Argo CD Application.

The commands below assume they are run from the repository root.
The example cluster name is `kiratech-l2`.

## Build and deploy

These instructions are a draft until they have been rehearsed on a
clean cluster.

Check the selected cluster and its node:

    kubectl config current-context
    kubectl get nodes

Confirm the context is the intended local cluster before continuing.

Build the modified frontend image:

    docker build -t boutique-frontend:metrics-v2 ./src/frontend

Load it into the kind cluster:

    kind load docker-image boutique-frontend:metrics-v2 --name kiratech-l2

Create the namespaces if they do not already exist:

    kubectl create namespace boutique-dev
    kubectl create namespace boutique-prod

The commands above report an error if the namespace already exists;
check existing namespaces before running them.

### Create the dev Redis Secret

Create the namespaces first. Then, in PowerShell, generate a fresh local
demo credential and temporary configuration files:

```powershell
$redisTempDir = Join-Path $env:TEMP ("boutique-redis-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $redisTempDir | Out-Null

$redisBytes = New-Object byte[] 24
$redisRng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
$redisRng.GetBytes($redisBytes)
$redisRng.Dispose()
$redisPassword = [System.BitConverter]::ToString($redisBytes).Replace("-", "").ToLower()

$redisConfigPath = Join-Path $redisTempDir "redis.conf"
$redisConnectionPath = Join-Path $redisTempDir "connection"

[System.IO.File]::WriteAllText($redisConfigPath, "requirepass $redisPassword`n")
[System.IO.File]::WriteAllText($redisConnectionPath, "redis-cart:6379,password=$redisPassword")
```

Create the Secret from the files:

```powershell
kubectl create secret generic boutique-redis-auth -n boutique-dev --from-file=redis.conf="$redisConfigPath" --from-file=connection="$redisConnectionPath"
```

Confirm it exists without printing its values:

```powershell
kubectl get secret boutique-redis-auth -n boutique-dev
```

After successful creation, delete the temporary files:

```powershell
Remove-Item -LiteralPath $redisConfigPath, $redisConnectionPath
Remove-Item -LiteralPath $redisTempDir
$redisPassword = $null
```

Do not commit the files or print the Secret values. If the Secret
already exists, the create command will fail; do not overwrite or
rotate it without coordinating the Redis and cart configuration.

This is a local demonstration. Production use requires an appropriate
secret-management system, access controls, encryption, and a tested
rotation procedure.

Apply the overlays:

    kubectl apply -k ./challenge/overlays/dev
    kubectl apply -k ./challenge/overlays/prod

Check the Pods:

    kubectl get pods -n boutique-dev
    kubectl get pods -n boutique-prod

Apply the dev monitoring resources:

    kubectl apply -k ./challenge/monitoring

Wait for Prometheus to become ready:

    kubectl rollout status deployment/prometheus -n boutique-dev

The monitoring resources are separate from the dev application overlay.


The Ingress requires Traefik. See the runbook for the pinned chart
version, installation command, and local port-forward.

## Verify the deployment

Check that the dev and prod Pods are ready:

    kubectl get pods -n boutique-dev
    kubectl get pods -n boutique-prod




Inspect the dev Ingress:

    kubectl get ingress -n boutique-dev
    kubectl describe ingress boutique -n boutique-dev

After installing Traefik, start a local port-forward:

    kubectl port-forward -n traefik service/traefik 8083:80

Keep that terminal open and visit:

- http://boutique.localhost:8083/
- http://boutique.localhost:8083/metrics

Change the currency in the shop and confirm the displayed prices
change. The metric counts home-page GET and HEAD requests, including
traffic from the load generator. It resets when the frontend process
restarts. The endpoint is currently implemented in dev only.

For failure diagnosis and rollback, follow the operations runbook.

To inspect collected metrics, follow the Prometheus instructions in the
[operations runbook](runbook.md). Prometheus uses temporary `emptyDir`
storage in this local demo, so its history is lost if the Pod is replaced.

A PowerShell smoke test for the dev home page and metric is documented
in the [operations runbook](runbook.md).


## CI workflow

The Challenge CI workflow renders the dev, prod, and monitoring
configurations, runs the existing frontend Go tests, and builds the
frontend image.

The workflow, including the frontend Go test steps, completed
successfully on GitHub Actions for the `kiratech-challenge` branch.

The frontend Go tests include a unit test for the home-page counter and
metric output. The tests passed locally and in GitHub Actions.

The workflow does not deploy to Kubernetes or test the running
application. The separate smoke test was run locally.

The demo procedure and failure scenario are described in the
[operations runbook](runbook.md). The full end-to-end sequence still
needs to be rehearsed from a clean environment.

## GitOps deployment example

The dev GitOps configuration uses an Argo CD AppProject and
Application in `challenge/gitops/`. The project permits the
challenge repository and the `boutique-dev` destination.

Argo CD Core v3.6.4 was installed in the local rehearsal cluster.
The Application automatically synchronized the dev overlay from the
`kiratech-challenge` branch. Self-healing was tested by temporarily
changing the live frontend ConfigMap: Argo CD restored the value from
Git and the Application returned to Synced.

If configured and verified, Argo CD would automatically synchronize
the dev application with Git and correct changes made directly in
the cluster. Automatic pruning is disabled. To roll back a GitOps
change, update or revert the configuration in Git; a manual cluster
change may be overwritten by self-healing.

A Git-to-cluster synchronization was also verified. An annotation
was added to the frontend ConfigMap in Git and pushed to the
challenge branch. Argo CD automatically synchronized the corrected
commit, and the annotation was confirmed on the live ConfigMap.
The Application reported Synced and Healthy.

Before using the example:

- Install Argo CD and ensure it can access the repository.
- Create the `boutique-dev` namespace and Redis authentication Secret
  using the setup instructions above.
- Build and load the frontend image specified by the dev overlay into
  the target kind cluster.
- Install and configure Traefik if using the dev Ingress.


### Reproduce the Argo CD Core test

Confirm that `kubectl` targets the intended cluster. The dev
namespace, Redis Secret, and local frontend image must already exist
as described in the setup instructions above.

Create the Argo CD namespace:

```powershell
kubectl create namespace argocd
```

Install Argo CD Core v3.6.4:

```powershell
kubectl apply --server-side -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/v3.6.4/manifests/core-install.yaml
```

Wait until the Argo CD Pods are ready:

```powershell
kubectl get pods -n argocd
```

Create the project and Application:

```powershell
kubectl apply -f ./challenge/gitops/argocd-project.yaml
kubectl apply -f ./challenge/gitops/argocd-application.yaml
```

Check the Application:

```powershell
kubectl get application boutique-dev -n argocd
kubectl describe application boutique-dev -n argocd
```

Automatic sync and self-healing are enabled. Argo CD can therefore
restore live changes to match Git, including changes made manually
for troubleshooting. The Application covers the dev overlay only.


## Fresh-clone rehearsal status

A separate clone of the GitHub branch was used to verify that:

- The frontend Go tests passed.
- The frontend image built locally using Docker's cache.
- The dev, prod, and monitoring configurations rendered successfully.
- The smoke-test script passed against the existing dev deployment.

A full deployment from a clean Kubernetes cluster has not yet been
rehearsed. The local laptop had limited free memory, so a second full
cluster was not started alongside the existing environments.

A separate kind cluster was created with its own kubeconfig. In that
cluster, the dev image was built using Docker's cache and loaded into
the node. A new dev namespace and Redis Secret were created, and the
dev overlay was applied.

All 12 dev application Pods reached 1/1 Running. Redis rejected an
unauthenticated ping with NOAUTH. The shop opened through a direct
frontend port-forward; currency conversion, adding and retaining a
cart item, and the frontend metric were checked successfully.

The rehearsal cluster was later restarted. Prometheus and Traefik
were installed, and the prod overlay was applied. The Prometheus
frontend target reported UP. The dev shop worked through Traefik;
currency selection, the cart, and the frontend metric were checked.

The prod Pods became ready. The prod shop was accessed through a
direct port-forward; currency selection and the cart were checked.

To reduce resource use, the dev load generator was temporarily
scaled to zero. This was a staged rehearsal: the cluster was
stopped and restarted between the initial dev deployment and the
later checks. A complete uninterrupted setup from a new cluster
has not yet been rehearsed.