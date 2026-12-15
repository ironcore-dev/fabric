# Where to start in the code

| If you want to understand… | Start here |
| --- | --- |
| The schema accepted by Kubernetes | [API types](https://github.com/ironcore-dev/fabric/tree/main/api/v1alpha1) and [generated CRDs](https://github.com/ironcore-dev/fabric/tree/main/config/crd/bases) |
| The control-cluster manager | [Manager entry point](https://github.com/ironcore-dev/fabric/tree/main/cmd/fabric-controller-manager) and [Cell controller](https://github.com/ironcore-dev/fabric/blob/main/internal/controller/cell_controller.go) |
| Switch registration, claims and state | [Fabriclet CLI](https://github.com/ironcore-dev/fabric/tree/main/fabriclet/cli) and [device reconcilers](https://github.com/ironcore-dev/fabric/tree/main/fabriclet/internal/controller) |
| How a vendor runtime plugs in | [`cellruntime.Runtime`](https://github.com/ironcore-dev/fabric/blob/main/cellruntime/cellruntime.go) |
| How a SONiC backend applies configuration | [Script backend](https://github.com/ironcore-dev/fabric/blob/main/sonic/script.go) and [ConfigDB backend](https://github.com/ironcore-dev/fabric/blob/main/sonic/configdb.go) |

For a docs-only change, use [the VitePress build](../development/dev-docs.md); no cluster or switch is needed. Go changes should use the repository's `make test` target, which uses Kubernetes envtest. The e2e suite belongs on a dedicated test cluster, not your working cluster.

When changing the API, update the source types and regenerate manifests and client code with the repository's [Makefile targets](https://github.com/ironcore-dev/fabric/blob/main/Makefile) instead of editing generated files.
