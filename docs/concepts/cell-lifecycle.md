# The Cell lifecycle

A **Node** is the switch. A **Cell** is the configuration assigned to it.
They have separate lifetimes: a switch can stay registered while its Cell is replaced.

```mermaid
sequenceDiagram
  participant Operator
  participant K as Kubernetes API
  participant F as Fabriclet
  participant R as Switch runtime
  F->>K: Register Node and Interfaces
  Operator->>K: Create a Cell referencing the Node
  F->>K: Claim Node and record Bound
  F->>R: Apply configuration when no runtime Cell exists
  R-->>F: Report readiness
  F->>K: Update Cell phase
  Operator->>K: Request deletion during a maintenance window
  F->>R: Remove device configuration
  R-->>F: Report that configuration is gone
  F->>K: Mark Expired and allow deletion
  F->>K: Release the Node for its next Cell
```

## Bound is not Active

- **Bound** means the Node points to this exact Cell. The reference includes its namespace, name and UID. A different Cell aimed at the same Node waits with `NodeAlreadyBound`.
- **Pending** can mean the Node is occupied or the runtime has not finished applying or checking configuration. Read the `Bound` condition to distinguish them.
- **Active** means the backend currently reports readiness. It is not proof that every client or traffic path works.
- **Failed** is terminal for that Cell; diagnose the reported error before planning a replacement.
- **Expired** is part of deletion. The Fabriclet removes its finalizer after the runtime reports that the old configuration is absent.

## Planning a change

The API server makes a Cell's entire spec immutable at creation and rejects any change. Use replacement rather than editing an active Cell to change the applied configuration. Review the intended replacement first, plan for the outage, and confirm out-of-band access. The SONiC script backend can reboot the switch during apply and reset. Before creating the replacement, verify that deletion completed and that the Node's `spec.cellRef` cleared. Do not remove the finalizer just to speed up a routine change.

See [Troubleshooting](../usage/troubleshooting.md) if the Cell or claim does not clear.
