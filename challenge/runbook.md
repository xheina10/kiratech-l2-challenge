# Operations runbook

## Scenario: frontend image cannot be pulled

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

The dev overlay specifies the locally built `metrics-v1` image.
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

Roll back to the previous revision:

    kubectl rollout undo deployment/frontend -n boutique-dev

Check that the rollout completes:

    kubectl rollout status deployment/frontend -n boutique-dev

Check which image the Deployment now specifies:

    kubectl get deployment frontend -n boutique-dev -o jsonpath="{.spec.template.spec.containers[0].image}"

### Important

`rollout undo` changes the live Deployment, but does not update the
Kustomize overlay in Git. It may also produce a warning about the
last-applied-configuration annotation. Before applying the overlay
again, compare it with the intended recovery version and update the
configuration if needed.