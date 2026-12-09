// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"context"
	"fmt"

	"github.com/ironcore-dev/fabric/api/v1alpha1/applyconfiguration/api/v1alpha1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type InitInterfaceOptions struct {
	Name   string
	Handle string
}

type InitOptions struct {
	Interfaces []InitInterfaceOptions
}

func Init(ctx context.Context, c client.Client, nodeName, providerID string, opts InitOptions) error {
	fieldOwner := client.FieldOwner("node.fabriclet.ironcore.dev/" + nodeName)

	nodeSpec := v1alpha1.NodeSpec().WithProviderID(providerID)
	for _, ifaceOpts := range opts.Interfaces {
		nodeSpec.WithInterfaces(v1alpha1.InterfaceSpec().
			WithName(ifaceOpts.Name).
			WithHandle(ifaceOpts.Handle))
	}

	node := v1alpha1.Node(nodeName, "").WithSpec(nodeSpec)
	if err := c.Apply(ctx, node, fieldOwner); err != nil {
		return fmt.Errorf("applying node: %w", err)
	}

	return nil
}
