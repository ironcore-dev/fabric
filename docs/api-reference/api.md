# API Reference

## Packages
- [fabric.ironcore.dev/v1alpha1](#fabricironcoredevv1alpha1)


## fabric.ironcore.dev/v1alpha1

Package v1alpha1 contains API Schema definitions for the fabric v1alpha1 API group.

### Resource Types
- [Cell](#cell)
- [Interface](#interface)
- [Node](#node)



#### AdminState

_Underlying type:_ _string_





_Appears in:_
- [InterfaceSpec](#interfacespec)

| Field | Description |
| --- | --- |
| `Up` |  |
| `Down` |  |


#### Cell



Cell is the Schema for the cells API





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `fabric.ironcore.dev/v1alpha1` | | |
| `kind` _string_ | `Cell` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[CellSpec](#cellspec)_ | spec defines the desired state of Cell |  | Required: \{\} <br /> |
| `status` _[CellStatus](#cellstatus)_ | status defines the observed state of Cell |  | Optional: \{\} <br /> |


#### CellPhase

_Underlying type:_ _string_





_Appears in:_
- [CellStatus](#cellstatus)

| Field | Description |
| --- | --- |
| `Pending` |  |
| `Active` |  |
| `Expired` |  |
| `Failed` |  |


#### CellSpec



CellSpec defines the desired state of Cell.



_Appears in:_
- [Cell](#cell)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `nodeRef` _[LocalObjectReference](#localobjectreference)_ |  |  |  |
| `id` _string_ |  |  |  |
| `hostname` _string_ |  |  |  |
| `ips` _string array_ |  |  |  |
| `prefixes` _string array_ |  |  |  |
| `peers` _[Peer](#peer) array_ |  |  |  |


#### CellStatus



CellStatus defines the observed state of Cell.



_Appears in:_
- [Cell](#cell)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `phase` _[CellPhase](#cellphase)_ | Phase is the phase a Cell is in. |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#condition-v1-meta) array_ | Conditions represent the current state of the Cell resource.<br />Each condition has a unique type and reflects the status of a specific aspect of the resource.<br />Standard condition types include:<br />- "Available": the resource is fully functional<br />- "Progressing": the resource is being created or updated<br />- "Degraded": the resource failed to reach or maintain its desired state<br />The status of each condition is one of True, False, or Unknown. |  | Optional: \{\} <br /> |


#### Interface



Interface is the Schema for the interfaces API





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `fabric.ironcore.dev/v1alpha1` | | |
| `kind` _string_ | `Interface` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[InterfaceSpec](#interfacespec)_ | spec defines the desired state of Interface |  | Required: \{\} <br /> |
| `status` _[InterfaceStatus](#interfacestatus)_ | status defines the observed state of Interface |  | Optional: \{\} <br /> |


#### InterfaceSpec



InterfaceSpec defines the desired state of Interface.



_Appears in:_
- [Interface](#interface)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `nodeRef` _[LocalObjectReference](#localobjectreference)_ | NodeRef references the node this interface belongs to. |  |  |
| `handle` _string_ | Handle is the provider specific handle of this interface. |  |  |
| `adminState` _[AdminState](#adminstate)_ | AdminState is the administrative state of the interface. | Up |  |


#### InterfaceStatus



InterfaceStatus defines the observed state of Interface.



_Appears in:_
- [Interface](#interface)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `operationState` _[OperationState](#operationstate)_ | OperationState is the actual operation state the interface has. |  |  |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#condition-v1-meta) array_ | Conditions represent the current state of the Interface resource.<br />Each condition has a unique type and reflects the status of a specific aspect of the resource.<br />Standard condition types include:<br />- "Available": the resource is fully functional<br />- "Progressing": the resource is being created or updated<br />- "Degraded": the resource failed to reach or maintain its desired state<br />The status of each condition is one of True, False, or Unknown. |  | Optional: \{\} <br /> |


#### LocalObjectReference







_Appears in:_
- [CellSpec](#cellspec)
- [InterfaceSpec](#interfacespec)
- [Peer](#peer)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |


#### NamespacedUIDReference







_Appears in:_
- [NodeSpec](#nodespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `namespace` _string_ |  |  |  |
| `name` _string_ |  |  |  |
| `uid` _[UID](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#uid-types-pkg)_ |  |  |  |


#### Node



Node is the Schema for the nodes API





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `fabric.ironcore.dev/v1alpha1` | | |
| `kind` _string_ | `Node` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[NodeSpec](#nodespec)_ | spec defines the desired state of Node |  | Required: \{\} <br /> |
| `status` _[NodeStatus](#nodestatus)_ | status defines the observed state of Node |  | Optional: \{\} <br /> |


#### NodeSpec



NodeSpec defines the desired state of Node



_Appears in:_
- [Node](#node)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `providerID` _string_ | ProviderID is the provider internal ID of the node. |  |  |
| `cellRef` _[NamespacedUIDReference](#namespaceduidreference)_ | CellRef references the active Cell configuration for this Node, if any. |  |  |


#### NodeStatus



NodeStatus defines the observed state of Node.



_Appears in:_
- [Node](#node)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#condition-v1-meta) array_ | Conditions represent the current state of the Node resource.<br />Each condition has a unique type and reflects the status of a specific aspect of the resource.<br />Standard condition types include:<br />- "Available": the resource is fully functional<br />- "Progressing": the resource is being created or updated<br />- "Degraded": the resource failed to reach or maintain its desired state<br />The status of each condition is one of True, False, or Unknown. |  | Optional: \{\} <br /> |


#### OperationState

_Underlying type:_ _string_





_Appears in:_
- [InterfaceStatus](#interfacestatus)

| Field | Description |
| --- | --- |
| `Up` |  |
| `Down` |  |
| `Unknown` |  |


#### Peer







_Appears in:_
- [CellSpec](#cellspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `interfaceRef` _[LocalObjectReference](#localobjectreference)_ |  |  |  |
| `dhcpRelay` _string_ |  |  |  |


