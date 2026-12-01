# Architecture

## Application

Online Boutique is an open-source demo shop composed of multiple
services. The frontend serves the website over HTTP. Internal
application services generally communicate using gRPC.

## Simplified application flow

```mermaid
flowchart LR
    Browser -->|HTTP via local port-forward| Traefik
    Traefik -->|Ingress: boutique.localhost| Frontend
    LoadGenerator -->|HTTP| Frontend
    Frontend --> Currency
    Frontend --> Catalog
    Frontend --> Cart
    Frontend --> Checkout
    Frontend --> Recommendations
    Frontend --> Ads
    Cart -->|Redis protocol| Redis
    Checkout --> Catalog
    Checkout --> Currency
    Checkout --> Cart
    Checkout --> Payment
    Checkout --> Shipping
    Checkout --> Email
```

This diagram shows selected components and dependencies; it does not
represent every call or establish the order of checkout operations.

## Environments

The dev and prod overlays deploy into separate namespaces,
`boutique-dev` and `boutique-prod`, on the same local kind cluster.
They share the same node and underlying resources.

For the dev Ingress demonstration, Traefik was installed in the
`traefik` namespace using chart version 43.0.0 and a ClusterIP Service.

The dev Ingress routes HTTP requests for `boutique.localhost` to the
frontend Service on port 80. For the local demonstration, a
`kubectl port-forward` connects local port 8083 to Traefik's Service.

No TLS is configured for this local demonstration. The `/` prefix 
also matches `/metrics`; athe metric was reachable through this route
during the local check. 
A production design should decide how to restrict access to metrics.



## Storage

The cart service is configured to reach `redis-cart:6379`.
The Redis Deployment uses an `emptyDir` volume. Its contents are lost
when the Redis Pod is removed or replaced, so this demo does not provide
durable cart storage across Pod replacement.

## Current dev-specific changes

The dev overlay selects a locally built frontend image that exposes
`/metrics`. It also disables automatic ServiceAccount token mounting
for the frontend Pod. These changes have been checked in dev; the prod
overlay still uses the upstream frontend configuration.

The dev frontend reads `FRONTEND_MESSAGE` from the `frontend-config`
ConfigMap. The value "Development environment" was verified in the
shop header.

This is non-sensitive configuration. The frontend reads the environment
variable at startup, so a change to the ConfigMap value requires new
frontend Pods before the application sees it.