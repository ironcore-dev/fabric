# Architecture

Fabric runs a controller manager in the control cluster and a Fabriclet associated with each managed device. A runtime implements the provider-specific operations used by that Fabriclet.

```mermaid
flowchart LR
    U[Fabric API client] --> API[Control cluster API]
    M[Controller manager] <--> API
    API <--> FL[Fabriclet]
    FL --> RT[Provider runtime]
    RT --> S[Switch]
```

| Component | Responsibility |
| --- | --- |
| [Fabric API](https://github.com/ironcore-dev/fabric/tree/main/api/v1alpha1) | Stores Nodes, Interfaces and Cells and exposes their observed state. |
| [Controller manager](https://github.com/ironcore-dev/fabric/tree/main/cmd/fabric-controller-manager) | Runs cluster-side reconciliation. |
| [Fabriclet](https://github.com/ironcore-dev/fabric/tree/main/fabriclet) | Registers the managed Node and Interfaces, claims the Node for one Cell, and reconciles the Cell through its runtime. |
| [Runtime interface](https://github.com/ironcore-dev/fabric/blob/main/cellruntime/cellruntime.go) | Defines the device operations used by the Fabriclet. |
| [SONiC runtime](https://github.com/ironcore-dev/fabric/tree/main/sonic) | Provides the script backend and the ConfigDB backend (`ConfigDBRuntime`). |

The intended SONiC bootstrap flow is separate: SONiC Operator can use ZTP to start the Fabriclet, but Fabric does not rely on the SONiC Operator API. See [SONiC switch onboarding](sonic-switch-onboarding.md).
