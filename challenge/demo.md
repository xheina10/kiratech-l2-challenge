# Technical demo checklist

## Before the demo

- Start Docker Desktop and the kind cluster.
- Confirm the `kind-kiratech-l2` context and a Ready node.
- Follow the README to build and load the dev frontend image, create
  the required dev Secret, deploy the overlays and monitoring, and
  install Traefik.
- Confirm the required port-forwards are available.
- Keep the runbook open for troubleshooting and recovery commands.

The full setup from a clean cluster has not yet been rehearsed.

## Demo sequence

1. Explain the repository structure and the upstream application.
2. Explain the architecture, main services, protocols, and dev/prod
   namespaces.
3. Build the frontend image.
4. Explain and show the Kubernetes deployment configuration.
5. Check Pods, Services, the dev Ingress, and configuration.
6. Open the dev shop, change currency, and add an item to the cart.
7. Show frontend health checks, application logs, and the metric.
8. Show the Prometheus frontend target and query the metric.
9. Demonstrate a frontend image update and inspect the rollout.
10. Introduce the documented image-pull failure, inspect Pod events,
    recover using the dev overlay, and verify the shop again.
    If Argo CD is managing dev, follow the runbook to temporarily disable
    automatic sync before introducing the failure. After recovery, restore
    automatic sync and check that the Application is Synced.
11. Explain or demonstrate rollback, including the need to keep the
    Git configuration aligned with the intended version.
12. Present the Krateo proposal and its limitations.
13. Present a concrete AI-use example, including the input, suggestion,
    verification, and result.

## Limitations to explain

- Dev and prod share one local kind cluster.
- The custom metric, Ingress, and Redis authentication are currently
  demonstrated in dev.
- Prometheus and Redis use temporary storage in this demo.
- The CI workflow renders configuration, runs Go tests, and builds an
  image; it does not deploy or run the live smoke test.
- Krateo is an integration proposal, not an installed proof of concept.
- A full clean-cluster deployment rehearsal remains outstanding.