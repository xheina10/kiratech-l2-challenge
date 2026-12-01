# Architecture

## Application

Online Boutique is an open-source demo shop composed of multiple
services. The frontend serves the website over HTTP. Internal
application services generally communicate using gRPC.

## Simplified application flow

```mermaid
flowchart LR
    Browser -->|HTTP via local port-forward| Frontend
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

For the local checks, the frontend was accessed using
`kubectl port-forward`. The upstream `frontend-external` Service
requested a LoadBalancer, but no external IP was assigned in our
initial check. An Ingress still needs to be designed and demonstrated.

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