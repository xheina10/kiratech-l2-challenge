# AI usage

## Tool and approach

I used AI models as an assistant to explain concepts, review commands,
suggest implementation steps, and help interpret Kubernetes output.
I reviewed the suggestions and ran the commands manually.

## Example 1: understanding Service-to-Pod traffic

- Goal: understand how the frontend reaches the currency service.
- Approach: asked AI to explain labels, selectors, ports, and the
  connection between the currency Service and Pod.
- Output used: an explanation of how the Service selects a Pod and
  forwards traffic to its target port.
- Verification: inspected the Service and Pod with kubectl. The Service
  endpoint matched the currency Pod IP and port 7000. I also changed
  currency in the website and inspected currency service logs.
- Limit: the Service and Pod inspection alone does not prove which
  individual log entry came from my browser; the load generator also
  sends requests.

## Example 2: frontend image-pull failure

- Goal: practise diagnosing and recovering from a failed rollout.
- Approach: AI suggested using an invalid image tag in dev and
  inspecting the failing Pod's events.
- Output used: commands to list and describe the frontend Pods, then
  recover by reapplying the dev overlay.
- Verification: observed ErrImagePull and ImagePullBackOff, read the
  image-pull error in Events, reapplied the overlay, and confirmed the
  rollout succeeded. The shop, currency selection, and metrics endpoint
  worked after recovery.
- Limit: this failure was deliberately introduced. In a real incident,
  the same error could have a different cause, including registry access.

## Controls

- Review commands before running them and avoid destructive commands
  that I do not understand.
- Do not provide real secrets or sensitive customer data in prompts.
- Compare AI explanations and proposed changes with the actual
  manifests, command output, and application behavior.
- Clearly distinguish a suggestion or design proposal from something
  that has been implemented and verified.
## Example 3: Traefik chart configuration

- Goal: render the Traefik chart with a ClusterIP Service for the local
  Ingress demonstration.
- Initial AI suggestion: set `service.type=ClusterIP`.
- Result: Helm rejected the value because the chart schema did not
  allow `type` directly under `service`.
- Correction: we inspected the values file for chart version 43.0.0
  and used `service.spec.type=ClusterIP`.
- Verification: Helm rendered the chart successfully. After installation,
  the Traefik Pod was running, its Service was ClusterIP, and the dev
  shop and metric were reachable through the Ingress.