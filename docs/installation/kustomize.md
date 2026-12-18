# Install with Kustomize

Use a Kubernetes cluster intended for development or validation. From the repository root, use the toolchain in [`go.mod`](https://github.com/ironcore-dev/fabric/blob/main/go.mod), Docker with BuildKit, and `kubectl` pointed at the intended cluster.

Build the controller manager using an image name that your test cluster can pull. Publish it only to your approved registry, or load it into the test cluster using that cluster's local image-loading workflow.

Replace `<registry>` and `<tag>` with your own values before running these commands; the angle brackets are placeholders, not shell syntax.

```sh
make docker-build-controller-manager CONTROLLER_MANAGER_IMG=<registry>/fabric-controller-manager:<tag>
make install
make deploy CONTROLLER_MANAGER_IMG=<registry>/fabric-controller-manager:<tag>
```

The manager runs in Kubernetes. It does not install a Fabriclet on your devices. To build the SONiC Fabriclet image, use the separate target:

```sh
make docker-build-fabriclet FABRICLET_IMG=<registry>/fabriclet-sonic:<tag>
```

See [SONiC switch onboarding](../sonic-switch-onboarding.md) before starting a Fabriclet or creating a Cell. The [repository Makefile](https://github.com/ironcore-dev/fabric/blob/main/Makefile) is the source of truth for build and deployment targets.
