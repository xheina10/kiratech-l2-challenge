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