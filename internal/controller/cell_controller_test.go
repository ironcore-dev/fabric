// SPDX-FileCopyrightText: SAP SE or an SAP affiliate company and IronCore contributors
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"context"

	fabricv1alpha1 "github.com/ironcore-dev/fabric/api/v1alpha1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const defaultNamespace = "default"

var _ = Describe("CellReconciler", func() {
	It("reports when the referenced Node does not exist", func(ctx SpecContext) {
		cell := &fabricv1alpha1.Cell{
			ObjectMeta: metav1.ObjectMeta{Namespace: defaultNamespace, GenerateName: "missing-node-cell-"},
			Spec: fabricv1alpha1.CellSpec{
				NodeRef: fabricv1alpha1.LocalObjectReference{Name: "missing-node"},
			},
		}
		Expect(k8sClient.Create(ctx, cell)).To(Succeed())
		DeferCleanup(func(ctx context.Context) error {
			return client.IgnoreNotFound(k8sClient.Delete(ctx, cell))
		})

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cell), cell)).To(Succeed())
			g.Expect(meta.FindStatusCondition(cell.Status.Conditions, fabricv1alpha1.CellConditionTypeBound)).To(And(
				HaveField("Status", metav1.ConditionFalse),
				HaveField("Reason", "NodeNotFound"),
			))
		}).Should(Succeed())
	})

	It("leaves binding status to the Fabriclet when the Node exists", func(ctx SpecContext) {
		node := &fabricv1alpha1.Node{ObjectMeta: metav1.ObjectMeta{GenerateName: "existing-node-"}}
		Expect(k8sClient.Create(ctx, node)).To(Succeed())
		DeferCleanup(k8sClient.Delete, node)

		cell := &fabricv1alpha1.Cell{
			ObjectMeta: metav1.ObjectMeta{Namespace: defaultNamespace, GenerateName: "existing-node-cell-"},
			Spec: fabricv1alpha1.CellSpec{
				NodeRef: fabricv1alpha1.LocalObjectReference{Name: node.Name},
			},
		}
		Expect(k8sClient.Create(ctx, cell)).To(Succeed())
		DeferCleanup(k8sClient.Delete, cell)

		Consistently(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cell), cell)).To(Succeed())
			g.Expect(meta.FindStatusCondition(cell.Status.Conditions, fabricv1alpha1.CellConditionTypeBound)).To(BeNil())
		}).Should(Succeed())
	})
})

var _ = Describe("Cell validation", func() {
	It("rejects changes to the spec after creation", func(ctx SpecContext) {
		cell := &fabricv1alpha1.Cell{
			ObjectMeta: metav1.ObjectMeta{Namespace: defaultNamespace, GenerateName: "immutable-cell-"},
			Spec: fabricv1alpha1.CellSpec{
				NodeRef:  fabricv1alpha1.LocalObjectReference{Name: "immutable-node"},
				ID:       "1",
				Hostname: "leaf-01",
				Peers: []fabricv1alpha1.Peer{
					{InterfaceRef: fabricv1alpha1.LocalObjectReference{Name: "Ethernet0"}},
				},
			},
		}
		Expect(k8sClient.Create(ctx, cell)).To(Succeed())
		DeferCleanup(func(ctx context.Context) error {
			return client.IgnoreNotFound(k8sClient.Delete(ctx, cell))
		})

		for _, mutate := range []func(*fabricv1alpha1.Cell){
			func(c *fabricv1alpha1.Cell) { c.Spec.Hostname = "leaf-02" },
			func(c *fabricv1alpha1.Cell) {
				c.Spec.Peers = append(c.Spec.Peers, fabricv1alpha1.Peer{
					InterfaceRef: fabricv1alpha1.LocalObjectReference{Name: "Ethernet4"},
				})
			},
		} {
			changed := cell.DeepCopy()
			mutate(changed)
			err := k8sClient.Patch(ctx, changed, client.MergeFrom(cell))
			Expect(apierrors.IsInvalid(err)).To(BeTrue(), "expected Invalid error, got %v", err)
			Expect(err).To(MatchError(ContainSubstring("Cell spec is immutable")))
		}
	})
})
