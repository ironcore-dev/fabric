# SONiC Fabriclet and backends

SONiC Operator can bootstrap the switch and start the Fabriclet. Fabriclet owns the next part: registering the device in the control cluster and telling a runtime to apply or remove a Cell. Installing the Fabric controller manager alone does neither on the device.

## Select a backend

| Option | How it applies configuration | What to check first |
| --- | --- | --- |
| `--backend=script` (default) | Renders and runs SONiC configuration scripts on the host. | The switch image exposes the supported SONiC commands and the Fabriclet has the host access required by that deployment. |
| `--backend=configdb` | Applies Cells directly through `ConfigDBRuntime` (`ApplyCell`, `DeleteCell`, `CellStatus`); requires `--redis-address` for the SONiC Redis. | Validate it against your switch before relying on it; its operational readiness is not established here. |

Before reporting `Active`, the script runtime requires all configured BGP neighbors to be established (zero configured neighbors passes the check) and the Cell's VLAN interfaces to be up. It does not verify forwarding, so verify actual traffic paths separately.

## Registration inputs

`fabriclet-sonic` requires `--name` and accepts `--interface` (short form `-I`) for the ports to reconcile. The Fabriclet creates the Node and assigns each listed Interface to it. Inspect the registered resources before applying a Cell.

The Interface objects are **cluster-scoped**, and this CLI currently uses the supplied port name as the object name. Repeating `Ethernet0` for several Fabriclets in the same API server does not create one independent object per Node. Resolve the naming model before expanding beyond a single-switch lab.

See [SONiC switch onboarding](../sonic-switch-onboarding.md), [a single-leaf example](../usage/leaf-example.md), and the [Fabriclet entry point](https://github.com/ironcore-dev/fabric/blob/main/cmd/fabriclet-sonic/main.go).
