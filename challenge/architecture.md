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

## Main application components

| Component | Responsibility |
| --- | --- |
| Frontend | Serves the shop website over HTTP and calls internal services. |
| Product catalog | Provides product information. |
| Cart service | Adds, retrieves, and clears shopping-cart items. |
| Redis | Stores cart data for the cart service in this deployment. |
| Checkout service | Coordinates the order process and calls its dependencies. |
| Payment service | Simulates payment processing. |
| Shipping service | Provides shipping information and simulates shipping. |
| Email service | Simulates an order confirmation email. |
| Currency service | Converts prices between currencies. |
| Recommendation service | Suggests products. |
| Advertising service | Provides contextual ads. |
| Load generator | Sends simulated shopping traffic to the frontend. |

The frontend serves browser traffic using HTTP. Internal application
services generally communicate through gRPC; the cart service connects
to Redis using the Redis protocol.

## Environments

The dev and prod overlays deploy into separate namespaces,
`boutique-dev` and `boutique-prod`, on the same local kind cluster.
They share the same node and underlying resources.

For the dev Ingress demonstration, Traefik was installed in the
`traefik` namespace using chart version 43.0.0 and a ClusterIP Service.

The dev Ingress routes HTTP requests for `boutique.localhost` to the
frontend Service on port 80. For the local demonstration, a
`kubectl port-forward` connects local port 8083 to Traefik's Service.

In the dev overlay, the upstream frontend-external Service is
changed from LoadBalancer to ClusterIP. For the local rehearsal,
Traefik publishes its internal Service IP in the Ingress status.
Argo CD reported the dev Application as Synced and Healthy after
these changes. The address is internal; browser access still uses
a port-forward.

No TLS is configured for this local demonstration. The `/` prefix 
also matches `/metrics`; the metric was reachable through this route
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

## Delivery and monitoring

The repository contains the application source, the dev and prod
Kustomize overlays, and a separate monitoring configuration.

The Challenge CI GitHub Actions workflow renders the dev, prod, and
monitoring configurations, runs the frontend Go tests, and builds a
frontend image. The workflow has succeeded on GitHub Actions. It does
not deploy to Kubernetes or test the running application.

For the local dev deployment, the frontend image is built and loaded
into the kind cluster manually. The dev overlay selects that image.
The prod overlay currently selects the upstream frontend image.

In dev, Prometheus scrapes the frontend's `/metrics` endpoint. Operators
can inspect Pod status, events, probes, application logs, and the metric.

## Dev Redis authentication

In dev, Redis is configured to require a password. The cart service
receives its Redis connection configuration from the
`boutique-redis-auth` Kubernetes Secret. Redis receives its configuration
through a read-only Secret volume.

The Secret was created locally and its values are not stored in Git.
After applying the change, adding an item to the cart and refreshing it
worked. An unauthenticated `redis-cli ping` returned `NOAUTH`.

This local demo does not configure TLS between the cart service and
Redis. The Redis `emptyDir` remains non-durable across Pod replacement.
The TCP probes check whether the port is open, not whether the cart can
authenticate. The prod overlay has not received this authentication
change.
## Dev monitoring

Prometheus runs in the `boutique-dev` namespace. Its configuration is
stored in the `prometheus-config` ConfigMap, and it scrapes
`frontend.boutique-dev.svc:80/metrics` every 15 seconds.

The frontend target reported UP in Prometheus. A query for
`frontend_home_requests_total` returned a value that increased after
home-page activity.

This is a local demonstration:

- Prometheus stores its data in an `emptyDir` volume, so collected
  history is lost if the Prometheus Pod is removed or replaced.
- The scrape target is the frontend Service. This is suitable for the
  current single-replica frontend demo, but per-Pod discovery would be
  needed to reliably collect individual counters with multiple replicas.
- No alerts or durable metrics storage are configured.