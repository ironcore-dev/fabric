# Fabric concepts

Fabric describes the network inventory separately from the configuration currently assigned to it.

| Resource | What it represents |
| --- | --- |
| **Node** | A managed network device. It can have many Interfaces but at most one assigned Cell at a time. |
| **Interface** | A port belonging to a Node. Its administrative state is separate from its observed operational state. |
| **Cell** | The configuration unit assigned to a Node. It can include identity, IP addresses, prefixes and peers that reference Interfaces. |

The Fabriclet registers the inventory and uses its runtime to apply the Cell as a whole. The API server rejects changes to a Cell's `nodeRef`. Editing the remaining fields is not a supported way to reapply an active configuration. Delete the old Cell and wait for cleanup and release before assigning a replacement.

See [API Reference](../api-reference/api.md) for fields and resource scope, or [SONiC switch onboarding](../sonic-switch-onboarding.md) for an example.
