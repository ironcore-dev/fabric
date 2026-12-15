# Read a leaf Cell

This example is for one disposable lab switch, `leaf-01`. It shows how the parts fit together; do not apply the addresses or the Cell to a real fabric unchanged. Start with the [SONiC onboarding guide](../sonic-switch-onboarding.md) and make sure the Fabriclet has registered both ports.

| Example port | Physical purpose | Cell setting |
| --- | --- | --- |
| `Ethernet0` | Server-facing link | A peer with `dhcpRelay`; gets a VLAN/interface prefix. |
| `Ethernet4` | Fabric-facing uplink | A peer without `dhcpRelay`; configured as a routed BGP port. |

```yaml
apiVersion: fabric.ironcore.dev/v1alpha1
kind: Cell
metadata:
  name: leaf-01
  namespace: default
  labels:
    fabric.ironcore.dev/role: leaf
spec:
  nodeRef:
    name: leaf-01
  id: "42"
  hostname: leaf-01.fabric.example.com
  ips:
    - fd00:1234:5678:f2::
  prefixes:
    - fd00:1234:5678:f2::/64
    - fd00:1234:5678:f2:1::/80
  peers:
    - interfaceRef:
        name: Ethernet0
      dhcpRelay: fd00:1234:5678:3201::1
    - interfaceRef:
        name: Ethernet4
```

## How SONiC interprets it

- `id` is written as a quoted **numeric string**. The SONiC backends use it with the role to derive the ASN and router ID.
- `ips` contains bare loopback addresses. `prefixes` uses CIDR notation. The first prefix is the summary, then there is one interface prefix for each DHCP-relay peer, in relay-peer order. The routed uplink consumes no additional prefix entry.
- `dhcpRelay` is a bare IP address, not a host-and-port value. Spines do not accept DHCP-relay peers.
- Each peer references a registered Interface on the same Node, with a matching runtime handle. For example, `Ethernet0` must resolve to the SONiC port you actually intend to use.

Check the resource phase and read the runtime logs before treating the lab as ready. See [Troubleshooting](../usage/troubleshooting.md) for the read-only checks.
