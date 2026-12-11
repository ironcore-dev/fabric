# API reference

Group and version: `fabric.ironcore.dev/v1alpha1`.

| Kind | Scope | Key spec fields | Observed state |
| --- | --- | --- | --- |
| [`Node`](https://github.com/ironcore-dev/fabric/blob/main/api/v1alpha1/node_types.go) | Cluster | `providerID`, `cellRef` | `conditions` |
| [`Interface`](https://github.com/ironcore-dev/fabric/blob/main/api/v1alpha1/interface_types.go) | Cluster | `nodeRef`, `handle`, `adminState` (defaults to `Up`) | `operationState`, `conditions` |
| [`Cell`](https://github.com/ironcore-dev/fabric/blob/main/api/v1alpha1/cell_types.go) | Namespaced | `nodeRef`, `id`, `hostname`, `ips`, `prefixes`, `peers` | `phase`, `conditions` |

A Cell's `nodeRef` is immutable after creation. A peer identifies an interface through `interfaceRef` and may specify `dhcpRelay`; how those fields are implemented is runtime-specific.

The Cell phases defined by the API are `Pending`, `Active`, `Expired` and `Failed`. Check the `Bound` condition alongside the phase when debugging assignment.

For validation and field types, see the [generated CRD schemas](https://github.com/ironcore-dev/fabric/tree/main/config/crd/bases) or run `kubectl explain cells.fabric.ironcore.dev.spec` against a cluster with the Fabric CRDs installed.
