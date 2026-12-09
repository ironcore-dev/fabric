// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"fmt"

	"github.com/ironcore-dev/fabric/api/v1alpha1"
	cellruntimetesting "github.com/ironcore-dev/fabric/cellruntime/testing"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	. "sigs.k8s.io/controller-runtime/pkg/envtest/komega"
)

var _ = Describe("Node Controller", func() {
	It("should set the provider ID on the node", func(ctx SpecContext) {
		By("creating a node without provider ID")
		node := &v1alpha1.Node{
			ObjectMeta: metav1.ObjectMeta{
				GenerateName: nodeGeneratePrefix,
			},
		}
		Expect(k8sClient.Create(ctx, node)).To(Succeed())
		DeferCleanup(k8sClient.Delete, node)

		By("waiting for the node to report the provider ID")
		Eventually(Object(node)).Should(HaveField("Spec.ProviderID", Equal(fmt.Sprintf("fake://%s", node.Name))))
	})

	It("should reconcile inline interfaces and their status", func(ctx SpecContext) {
		node := &v1alpha1.Node{
			ObjectMeta: metav1.ObjectMeta{GenerateName: nodeGeneratePrefix},
			Spec: v1alpha1.NodeSpec{
				Interfaces: []v1alpha1.InterfaceSpec{{Name: testInterfaceName}},
			},
		}
		Expect(k8sClient.Create(ctx, node)).To(Succeed())
		DeferCleanup(k8sClient.Delete, node)

		By("waiting for the native interface handle and unknown state")
		Eventually(Object(node)).Should(And(
			HaveField("Spec.Interfaces", Equal([]v1alpha1.InterfaceSpec{{
				Name:   testInterfaceName,
				Handle: cellruntimetesting.ProviderName + "://" + testInterfaceName,
			}})),
			HaveField("Status.Interfaces", Equal([]v1alpha1.InterfaceStatus{{
				Name:           testInterfaceName,
				OperationState: v1alpha1.OperationStateUnknown,
			}})),
		))

		fakeCellRuntime.Lock()
		if fakeCellRuntime.InterfaceStates == nil {
			fakeCellRuntime.InterfaceStates = make(map[string]bool)
		}
		fakeCellRuntime.InterfaceStates[testInterfaceName] = false
		fakeCellRuntime.Unlock()

		By("updating the Node to trigger another reconciliation")
		base := node.DeepCopy()
		metav1.SetMetaDataAnnotation(&node.ObjectMeta, "fabric.ironcore.dev/test", "down")
		Expect(k8sClient.Patch(ctx, node, client.MergeFrom(base))).To(Succeed())

		By("waiting for the down state")
		Eventually(Object(node)).Should(HaveField("Status.Interfaces", Equal([]v1alpha1.InterfaceStatus{{
			Name:           testInterfaceName,
			OperationState: v1alpha1.OperationStateDown,
		}})))

		By("reporting the runtime interface state as up")
		fakeCellRuntime.Lock()
		fakeCellRuntime.InterfaceStates[testInterfaceName] = true
		fakeCellRuntime.Unlock()

		base = node.DeepCopy()
		metav1.SetMetaDataAnnotation(&node.ObjectMeta, "fabric.ironcore.dev/test", "up")
		Expect(k8sClient.Patch(ctx, node, client.MergeFrom(base))).To(Succeed())

		Eventually(Object(node)).Should(HaveField("Status.Interfaces", Equal([]v1alpha1.InterfaceStatus{{
			Name:           testInterfaceName,
			OperationState: v1alpha1.OperationStateUp,
		}})))

		By("removing stale interface status with the spec entry")
		base = node.DeepCopy()
		node.Spec.Interfaces = nil
		Expect(k8sClient.Patch(ctx, node, client.MergeFrom(base))).To(Succeed())
		Eventually(Object(node)).Should(HaveField("Status.Interfaces", BeEmpty()))
	})

	It("should release a binding to a non-existent cell", func(ctx SpecContext) {
		By("creating a node pointing at a non-existent cell")
		node := &v1alpha1.Node{
			ObjectMeta: metav1.ObjectMeta{
				GenerateName: nodeGeneratePrefix,
			},
			Spec: v1alpha1.NodeSpec{
				CellRef: &v1alpha1.NamespacedUIDReference{
					Namespace: nonExistentRef,
					Name:      nonExistentRef,
					UID:       nonExistentRef,
				},
			},
		}
		Expect(k8sClient.Create(ctx, node)).To(Succeed())
		DeferCleanup(k8sClient.Delete, node)

		By("waiting for the node to be released")
		Eventually(Object(node)).Should(HaveField("Spec.CellRef", BeNil()))
	})
})
