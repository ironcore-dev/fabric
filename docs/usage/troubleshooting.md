# Troubleshooting a Cell

Start with read-only checks in the control cluster. Substitute your namespace, Cell and Node names. The fully-qualified resource names avoid confusion with Kubernetes' built-in Nodes.

```sh
kubectl get cells.fabric.ironcore.dev -A
kubectl -n default describe cell.fabric.ironcore.dev leaf-01
kubectl get node.fabric.ironcore.dev leaf-01 -o yaml
kubectl get interfaces.fabric.ironcore.dev
```

| What you see | Check next |
| --- | --- |
| `Bound=False`, reason `NodeNotFound` | Check the Node name and confirm that the Fabriclet can authenticate, register resources and reach the control cluster. |
| `Bound=False`, reason `NodeAlreadyBound` | Inspect the Node's `spec.cellRef`. Find the existing Cell in its namespace and resolve that assignment before attempting another. |
| Bound, but no successful apply | Check that peer Interfaces exist on this Node and their handles belong to the selected runtime. Missing or invalid references can prevent the runtime from seeing the Cell at all. |
| Bound and `Pending` after apply | Look at the Fabriclet logs and check the reboot, expected BGP sessions and VLAN interfaces. A Kubernetes claim does not guarantee switch readiness. |
| `Failed` or event `ApplyCellTerminalError` | Read the exact validation error. Check the role, numeric ID, address formats, prefix count and port references against the [leaf example](../usage/leaf-example.md). |
| Event `ApplyCellError`, retrying, not `Failed` | Confirm the cell `id` is between 0 and 65535. An out-of-range `id` produces an invalid BGP router ID (`1.0.<id/256>.<id%256>`), which fails at apply as a non-terminal error, so the controller retries instead of setting the Cell to `Failed`. |
| Deletion is stuck | Keep the finalizer in place. Check whether the runtime can finish reset and report the Cell absent; confirm that the Node claim clears after deletion. |

Check the **control-cluster controller manager** for missing-Node conditions and the **Fabriclet on the device** for registration, runtime and cleanup errors. Where the Fabriclet was deployed as a container, get its logs through the device's approved management channel. Do not share Kubernetes credentials or unredacted switch configuration in bug reports.
