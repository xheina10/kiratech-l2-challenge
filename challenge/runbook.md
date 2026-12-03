# Operations runbook

## Scenario: frontend image cannot be pulled

### If Argo CD manages dev

The dev Argo CD Application has automatic sync and self-healing
enabled. A deliberate live image change may be corrected by Argo CD
before it can be inspected.

For this controlled local demo, temporarily disable automatic sync
on the `boutique-dev` Application:

```powershell
$argoPatchPath = Join-Path $env:TEMP "boutique-argocd-sync-policy.json"
'{"spec":{"syncPolicy":{"automated":null}}}' |
    Set-Content -Path $argoPatchPath -Encoding ascii

kubectl patch application boutique-dev -n argocd --type merge --patch-file $argoPatchPath
```

Confirm the intended Kubernetes context before running the command.
If Argo CD is not installed or does not manage dev, this step does
not apply.

### Symptoms

A new frontend Pod shows `ErrImagePull` or `ImagePullBackOff`.
The Deployment rollout may not complete.

### Investigate

List the frontend Pods:

    kubectl get pods -n boutique-dev -l app=frontend

Describe the failing Pod, replacing <pod-name> with its actual name:

    kubectl describe pod <pod-name> -n boutique-dev

Read the Events section. Check the image name and tag, whether the
image is available, and whether registry access or credentials are
required.

### Recovery for this local demo

The dev overlay specifies the locally built `metrics-v2` image.
Ensure that image has been built and loaded into the kind cluster,
then reapply the overlay:

    kubectl apply -k ./challenge/overlays/dev

Check the rollout:

    kubectl rollout status deployment/frontend -n boutique-dev

Confirm the image:

    kubectl get deployment frontend -n boutique-dev -o jsonpath="{.spec.template.spec.containers[0].image}"

### Verify

- The frontend Pod is 1/1 Running.
- The shop opens and currency selection works.
- The /metrics endpoint is visible.

For local browser access, if needed:

    kubectl port-forward -n boutique-dev service/frontend 8082:80

### Restore Argo CD automatic sync

After the dev overlay has been reapplied and the shop verified,
restore the policy used in this project:

```powershell
'{"spec":{"syncPolicy":{"automated":{"prune":false,"selfHeal":true}}}}' |
    Set-Content -Path $argoPatchPath -Encoding ascii

kubectl patch application boutique-dev -n argocd --type merge --patch-file $argoPatchPath
kubectl get application boutique-dev -n argocd
```

Check that the Application returns to Synced. Automatic sync can
change live resources to match the Git branch.


### Escalation

If the image name is correct but the pull still fails, collect the Pod
events and image reference, then escalate with the evidence to whoever
manages registry access or the deployment pipeline. Do not include
credentials in the incident notes.
## Deployment rollback

Inspect the frontend Deployment history:

    kubectl rollout history deployment/frontend -n boutique-dev

Inspect a particular revision, replacing <revision-number>:

    kubectl rollout history deployment/frontend -n boutique-dev --revision=<revision-number>

After inspecting the history, choose a known-good revision. Replace
<revision-number> with its number; do not type the angle brackets:

    kubectl rollout undo deployment/frontend -n boutique-dev --to-revision=<revision-number>

Do not assume the previous revision is healthy. For example, it
could contain the deliberately invalid image used in the failure
exercise. Confirm that the selected image is available to the
cluster before rolling back.

Check that the rollout completes:

    kubectl rollout status deployment/frontend -n boutique-dev

Check which image the Deployment now specifies:

    kubectl get deployment frontend -n boutique-dev -o jsonpath="{.spec.template.spec.containers[0].image}"

### Important

If Argo CD self-healing is enabled, it may undo a live rollback.
For a lasting GitOps rollback, also revert the intended configuration
in Git and verify the resulting sync.

`rollout undo` changes the live Deployment, but does not update the
Kustomize overlay in Git. It may also produce a warning about the
last-applied-configuration annotation. Before applying the overlay
again, compare it with the intended recovery version and update the
configuration if needed.

## Local dev Ingress

The dev Ingress uses Traefik and routes `boutique.localhost` to the
frontend Service on port 80. The local demo uses HTTP without TLS.

Add and update the Traefik chart repository:

    helm repo add traefik https://traefik.github.io/charts
    helm repo update traefik
The install command is for a new Helm release. If the `traefik`
release already exists, inspect it with `helm list -n traefik` before
deciding whether an update is needed.
Install the controller, after confirming the intended Kubernetes context:

    helm install traefik traefik/traefik --version 43.0.0 --namespace traefik --create-namespace --set service.spec.type=ClusterIP --wait --timeout 5m

For this local Argo CD rehearsal, publish Traefik's internal
Service IP in the Ingress status. First, read the ClusterIP:

```powershell
$traefikClusterIP = kubectl get service traefik -n traefik -o jsonpath="{.spec.clusterIP}"
```

Then update the existing Helm release:

```powershell
helm upgrade traefik traefik/traefik --version 43.0.0 --namespace traefik `
  --reuse-values `
  --set providers.kubernetesIngress.publishedService.enabled=false `
  --set "providers.kubernetesIngress.ingressEndpoint.ip=$traefikClusterIP" `
  --wait --timeout 5m
```

Confirm the intended Kubernetes context before running these
commands. The published IP is an internal ClusterIP, not a public
address. Access from the local computer still uses port-forwarding.
If the Traefik Service is recreated with a different ClusterIP,
repeat the upgrade with the new IP.

Apply the dev overlay:

    kubectl apply -k ./challenge/overlays/dev

Inspect the controller and route:

    kubectl get pods -n traefik
    kubectl get ingress -n boutique-dev
    kubectl describe ingress boutique -n boutique-dev

Forward a local port to Traefik:

    kubectl port-forward -n traefik service/traefik 8083:80

Keep the port-forward running and open:

- http://boutique.localhost:8083/
- http://boutique.localhost:8083/metrics

The `/` prefix also exposes `/metrics` through the local route. Restrict
metric access appropriately before using a comparable setup in production.
The prod overlay currently has no Ingress.

## Check dev Redis authentication

Check that the Secret exists without printing its values:

    kubectl get secret boutique-redis-auth -n boutique-dev

Check the Redis and cart Pods:

    kubectl get pods -n boutique-dev -l "app in (cartservice,redis-cart)"

Test Redis without supplying credentials:

    kubectl exec -n boutique-dev deployment/redis-cart -c redis -- redis-cli ping

Expected: Redis responds with `NOAUTH`.

Then add a product to the dev cart, open the cart, and refresh it to
check the application can store and retrieve the item.

The Secret must exist before applying the dev overlay. Its values are
created locally and are not committed to Git. See the README for the local Secret creation procedure.

## Check dev monitoring

Apply the monitoring resources:

    kubectl apply -k ./challenge/monitoring

Check Prometheus:

    kubectl rollout status deployment/prometheus -n boutique-dev
    kubectl get pods -n boutique-dev -l app=prometheus

Open the Prometheus interface:

    kubectl port-forward -n boutique-dev service/prometheus 9090:9090

Keep the port-forward open and visit:

- http://localhost:9090/targets
- http://localhost:9090/query

The frontend target should be UP. Query:

    frontend_home_requests_total

If the target is DOWN, inspect the target error, the frontend Service
and endpoints, and the Prometheus Pod logs.

Prometheus uses `emptyDir` storage in this demo, so history is lost when
its Pod is removed or replaced.

## Dev smoke test

With the dev application and Traefik running, start the port-forward:

    kubectl port-forward -n traefik service/traefik 8083:80

Keep that terminal open. From the repository root, run the smoke test
in a second PowerShell terminal:

    .\challenge\scripts\smoke-test.ps1

The script checks that the home page returns HTTP 200 and that the
frontend metric is present through the dev Ingress.

It does not test currency conversion, checkout, or Redis authentication.
Those require separate checks.