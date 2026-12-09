// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	fabricv1alpha1 "github.com/ironcore-dev/fabric/api/v1alpha1"
	fabricletcontroller "github.com/ironcore-dev/fabric/fabriclet/controller"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

var _ = Describe("Fabriclet registration", func() {
	It("creates a Node with native interface names idempotently", func(ctx SpecContext) {
		nodeName := "registration-node-" + rand.String(5)
		opts := fabricletcontroller.InitOptions{
			Interfaces: []fabricletcontroller.InitInterfaceOptions{
				{Name: testInterfaceName, Handle: "fake://" + testInterfaceName},
				{Name: "Ethernet4", Handle: "fake://Ethernet4"},
			},
		}

		Expect(fabricletcontroller.Init(ctx, k8sClient, nodeName, "fake://node", opts)).To(Succeed())
		Expect(fabricletcontroller.Init(ctx, k8sClient, nodeName, "fake://node", opts)).To(Succeed())

		node := &fabricv1alpha1.Node{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Name: nodeName}, node)).To(Succeed())
		DeferCleanup(k8sClient.Delete, node)

		Expect(node.Spec.ProviderID).To(Equal("fake://node"))
		Expect(node.Spec.Interfaces).To(HaveLen(len(opts.Interfaces)))
		for i, iface := range node.Spec.Interfaces {
			Expect(iface.Name).To(Equal(opts.Interfaces[i].Name))
			Expect(iface.Handle).To(Equal(opts.Interfaces[i].Handle))
		}
	})

	It("allows the same interface name on different Nodes", func(ctx SpecContext) {
		opts := fabricletcontroller.InitOptions{
			Interfaces: []fabricletcontroller.InitInterfaceOptions{
				{Name: "Ethernet0", Handle: "fake://Ethernet0"},
			},
		}
		nodeNames := []string{
			"registration-node-" + rand.String(5),
			"registration-node-" + rand.String(5),
		}

		for _, nodeName := range nodeNames {
			Expect(fabricletcontroller.Init(ctx, k8sClient, nodeName, "fake://"+nodeName, opts)).To(Succeed())
			node := &fabricv1alpha1.Node{}
			Expect(k8sClient.Get(ctx, client.ObjectKey{Name: nodeName}, node)).To(Succeed())
			DeferCleanup(k8sClient.Delete, node)
			Expect(node.Spec.Interfaces).To(Equal([]fabricv1alpha1.InterfaceSpec{{
				Name:   "Ethernet0",
				Handle: "fake://Ethernet0",
			}}))
		}
	})
})
