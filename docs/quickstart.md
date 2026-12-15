# Quickstart

Fabric separates the Kubernetes resources describing a switch from the software that configures the switch. Start with a test control cluster and a lab switch, not a production device.

1. [Install the Fabric CRDs and controller manager](installation/kustomize.md) in the control cluster.
2. Start the `fabriclet-sonic` binary or container on your lab switch. The Fabriclet needs control-cluster access and runtime-specific access to the switch. See [SONiC switch onboarding](sonic-switch-onboarding.md) for the bootstrap and example resources.
3. Confirm that the Fabriclet has registered its Node and Interfaces before creating a Cell.
4. Create a Cell that references the registered Node and Interfaces. Check its `Bound` condition and phase; `Active` means the runtime reported a successful apply.

To inspect the resources without changing them:

```sh
kubectl get nodes.fabric.ironcore.dev
kubectl get interfaces.fabric.ironcore.dev
kubectl get cells.fabric.ironcore.dev -A
```

::: warning Configuration changes
Treat a Cell as a complete switch configuration, not an incremental change. Replacing a Cell requires deleting the old one; the runtime resets the switch during deletion. Plan for interruption and confirm that the Node has been released before creating the replacement.
:::

Next, [read a leaf Cell](usage/leaf-example.md) to see how ports and prefixes fit together, or see the [Cell lifecycle](concepts/cell-lifecycle.md) to understand the difference between `Bound` and `Active`. If the Cell is not ready, start with [Troubleshooting](usage/troubleshooting.md).
