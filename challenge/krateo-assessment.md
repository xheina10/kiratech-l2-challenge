# Krateo assessment

## Scope

This document proposes how Krateo could provide a self-service
deployment path for Online Boutique. Krateo has not been installed or
integrated in this project; the design below is a proposal.

## Goal

A platform team could offer an approved application template so
internal teams can request an environment using a limited set of
inputs, while reusing standard deployment and security configuration.

## Existing project

The current project uses Kustomize overlays for dev and prod on a
local kind cluster. The dev overlay includes an Ingress and a custom
frontend image. Traefik is installed separately using Helm.

## Krateo concepts

A CompositionDefinition describes a reusable service blueprint.
A Composition represents an instance requested from that blueprint.

The Krateo Core Provider documentation describes a Helm chart and a
values.schema.json schema as part of this approach. Our current
Kustomize configuration would require a compatible integration or
adaptation; this project has not implemented or tested that step.

Reference:
https://docs.krateo.io/key-concepts/kco/architecture/

## Proposed inputs for a consuming team

| Input | Example | Purpose |
| --- | --- | --- |
| Service name | boutique | Identifies the requested application |
| Namespace | boutique-dev | Specifies where resources will run |
| Environment | dev | Selects the dev or prod profile |
| Resource profile | small | Selects approved CPU and memory settings |
| Ingress hostname | boutique.localhost | Defines the requested HTTP hostname |
| Repository | application Git URL | Identifies the configuration source |
| Owner | retail-team | Identifies the team responsible for the service |
| Application tier | internal | Describes the service's classification |

## Proposed self-service flow

```mermaid
flowchart LR
    Team -->|Provides approved inputs| Request
    Request --> Blueprint
    Blueprint --> Namespace
    Blueprint --> AppConfig[Application configuration]
    Blueprint --> Access[Service account and access rules]
    Blueprint --> Ingress
    Blueprint --> Monitoring[Monitoring configuration]
    AppConfig --> Kubernetes
    Namespace --> Kubernetes
    Access --> Kubernetes
    Ingress --> Kubernetes
    Monitoring --> Kubernetes
```

The platform team would define and maintain the blueprint. A consuming
team would request an instance using approved inputs. Appropriate
Krateo integrations or providers would be needed for any external
pipeline, database, or cloud resource.

This is a conceptual design, not an installed or validated integration.
## Potential benefits

- Teams can request environments through a consistent process.
- The platform team can provide approved defaults for resources,
  access, monitoring, and application configuration.
- Ownership and configuration can be recorded consistently.
- Teams may spend less time assembling common infrastructure manually.

## Prerequisites

- A supported Kubernetes environment and the resources needed to run
  Krateo and its dependencies.
- A compatible, versioned service blueprint and a schema that validates
  consumer inputs.
- A decision on how the current Kustomize configuration will be
  integrated with, or adapted to, the chosen Krateo approach.
- Suitable identity, RBAC, network access, and integrations for the
  resources the blueprint is allowed to manage.
- A platform team responsible for operating Krateo and maintaining
  blueprint versions.
## Limits and risks

- A blueprint and its integrations need development, testing, upgrades,
  and ongoing maintenance.
- Incorrect permissions or overly flexible inputs could allow teams to
  create resources outside their intended scope.
- Secrets require an appropriate external handling strategy; they
  should not be placed in plain text in consumer requests or Git.
- A shared local kind cluster does not provide production-grade
  isolation or resilience.
- External databases, pipelines, and cloud resources require suitable
  integrations; the diagram alone does not demonstrate them.
- Conflicts can occur if multiple tools manage the same resources
  without clear ownership.

## Recommendation

Do not make Krateo a dependency of the initial local demo. First,
complete and document the application deployment and operational
checks. If a team needs to offer this deployment repeatedly, evaluate
a small Krateo proof of concept with a compatible blueprint, restricted
inputs, and clear ownership of the resulting resources.

No Krateo proof of concept has been implemented or verified in this
challenge so far.