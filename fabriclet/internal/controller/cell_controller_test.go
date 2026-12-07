// SPDX-FileCopyrightText: SAP SE or an SAP affiliate company and IronCore contributors
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"context"
	"net/netip"

	"github.com/ironcore-dev/fabric/api/v1alpha1"
	"github.com/ironcore-dev/fabric/cellruntime"
	cellruntimetesting "github.com/ironcore-dev/fabric/cellruntime/testing"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

const defaultNamespace = "default"

var _ = Describe("CellController", func() {
	var (
		node  *v1alpha1.Node
		iface *v1alpha1.Interface
	)
	BeforeEach(func(ctx SpecContext) {
		node = &v1alpha1.Node{
			ObjectMeta: metav1.ObjectMeta{
				GenerateName: nodeGeneratePrefix,
			},
		}
		Expect(k8sClient.Create(ctx, node)).To(Succeed())

		DeferCleanup(k8sClient.Delete, node)

		iface = &v1alpha1.Interface{
			ObjectMeta: metav1.ObjectMeta{
				GenerateName: "interface-",
			},
			Spec: v1alpha1.InterfaceSpec{
				NodeRef: v1alpha1.LocalObjectReference{
					Name: node.Name,
				},
			},
		}
		Expect(k8sClient.Create(ctx, iface)).To(Succeed())

		DeferCleanup(k8sClient.Delete, iface)
	})

	It("should reconcile the cell", func(ctx SpecContext) {
		By("creating a cell")
		cell := &v1alpha1.Cell{
			ObjectMeta: metav1.ObjectMeta{
				Namespace:    defaultNamespace,
				GenerateName: "cell-",
			},
			Spec: v1alpha1.CellSpec{
				NodeRef: v1alpha1.LocalObjectReference{
					Name: node.Name,
				},
				Hostname: "host.example.org",
				IPs: []string{
					"ffee:ffee::1",
				},
				Prefixes: []string{
					"ffee:ffee::/64",
				},
				Peers: []v1alpha1.Peer{
					{
						InterfaceRef: v1alpha1.LocalObjectReference{Name: iface.Name},
						DHCPRelay:    "dhcp.example.org",
					},
				},
			},
		}
		Expect(k8sClient.Create(ctx, cell)).To(Succeed())
		cellKey := client.ObjectKeyFromObject(cell)

		DeferCleanup(func(ctx context.Context) error {
			return client.IgnoreNotFound(k8sClient.Delete(ctx, cell))
		})

		By("waiting for the Fabriclet to bind and apply the cell")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, cellKey, cell)).To(Succeed())
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(node), node)).To(Succeed())
			g.Expect(node.Spec.CellRef).To(Equal(&v1alpha1.NamespacedUIDReference{
				Namespace: cell.Namespace,
				Name:      cell.Name,
				UID:       cell.UID,
			}))
			g.Expect(cell.Status.Phase).To(Equal(v1alpha1.CellPending))
			g.Expect(meta.FindStatusCondition(cell.Status.Conditions, v1alpha1.CellConditionTypeBound)).To(And(
				HaveField("Status", metav1.ConditionTrue),
				HaveField("Reason", "Bound"),
			))
			g.Expect(controllerutil.ContainsFinalizer(cell, NodeFinalizer(node.Name))).To(BeTrue())

			fakeCellRuntime.RLock()
			defer fakeCellRuntime.RUnlock()

			desiredCfg := &cellruntime.CellConfig{
				Metadata: cellruntime.CellMetadata{
					Namespace: cell.Namespace,
					Name:      cell.Name,
					UID:       string(cell.UID),
				},
				Hostname: "host.example.org",
				LoopbackIPs: []netip.Addr{
					netip.MustParseAddr("ffee:ffee::1"),
				},
				Prefixes: []netip.Prefix{
					netip.MustParsePrefix("ffee:ffee::/64"),
				},
				Peers: []cellruntime.Peer{
					{
						Interface: &cellruntime.Interface{
							Metadata: cellruntime.InterfaceMetadata{
								Name: iface.Name,
								UID:  string(iface.UID),
							},
							ID: iface.Name,
						},
						DHCPRelay: "dhcp.example.org",
					},
				},
			}

			g.Expect(fakeCellRuntime.Cells[node.Name]).To(HaveField("Config", desiredCfg))
		}).To(Succeed())

		By("setting the fake cell status to active")
		func() {
			fakeCellRuntime.Lock()
			defer fakeCellRuntime.Unlock()

			fakeCellRuntime.Cells[node.Name].Status.Phase = cellruntime.CellPhaseActive
		}()

		By("waiting for the cell to be active")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, cellKey, cell)).To(Succeed())
			g.Expect(cell.Status.Phase).To(Equal(v1alpha1.CellActive))
		}).To(Succeed())

		By("deleting the cell")
		Expect(k8sClient.Delete(ctx, cell)).To(Succeed())

		By("waiting for the cell to be gone and the runtime to be reset")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, cellKey, cell)).To(Satisfy(apierrors.IsNotFound))

			fakeCellRuntime.RLock()
			defer fakeCellRuntime.RUnlock()
			g.Expect(fakeCellRuntime.Cells[node.Name]).To(BeNil())
		}).Should(Succeed())
	})

	It("should resolve peer ports from the interface handle", func(ctx SpecContext) {
		By("creating an interface named per node with the port in its handle")
		portIface := &v1alpha1.Interface{
			ObjectMeta: metav1.ObjectMeta{
				Name: node.Name + "-ethernet112",
			},
			Spec: v1alpha1.InterfaceSpec{
				NodeRef: v1alpha1.LocalObjectReference{Name: node.Name},
				Handle:  cellruntimetesting.ProviderName + "://Ethernet112",
			},
		}
		Expect(k8sClient.Create(ctx, portIface)).To(Succeed())
		DeferCleanup(k8sClient.Delete, portIface)

		By("creating a cell peering on the interface")
		cell := &v1alpha1.Cell{
			ObjectMeta: metav1.ObjectMeta{Namespace: defaultNamespace, GenerateName: "port-cell-"},
			Spec: v1alpha1.CellSpec{
				NodeRef: v1alpha1.LocalObjectReference{Name: node.Name},
				Peers: []v1alpha1.Peer{
					{InterfaceRef: v1alpha1.LocalObjectReference{Name: portIface.Name}},
				},
			},
		}
		Expect(k8sClient.Create(ctx, cell)).To(Succeed())
		DeferCleanup(func(ctx context.Context) error {
			return client.IgnoreNotFound(k8sClient.Delete(ctx, cell))
		})

		By("waiting for the runtime to receive the port from the handle")
		Eventually(func(g Gomega) {
			fakeCellRuntime.RLock()
			defer fakeCellRuntime.RUnlock()

			g.Expect(fakeCellRuntime.Cells[node.Name]).NotTo(BeNil())
			g.Expect(fakeCellRuntime.Cells[node.Name].Config.Peers).To(ConsistOf(
				HaveField("Interface", &cellruntime.Interface{
					Metadata: cellruntime.InterfaceMetadata{
						Name: portIface.Name,
						UID:  string(portIface.UID),
					},
					ID: "Ethernet112",
				}),
			))
		}).Should(Succeed())
	})

	It("reports when the requested Node is bound to another Cell", func(ctx SpecContext) {
		existingCell := &v1alpha1.Cell{
			ObjectMeta: metav1.ObjectMeta{Namespace: defaultNamespace, GenerateName: "existing-cell-"},
			Spec:       v1alpha1.CellSpec{NodeRef: v1alpha1.LocalObjectReference{Name: node.Name}},
		}
		Expect(k8sClient.Create(ctx, existingCell)).To(Succeed())
		DeferCleanup(k8sClient.Delete, existingCell)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(node), node)).To(Succeed())
			g.Expect(node.Spec.CellRef).To(Equal(&v1alpha1.NamespacedUIDReference{
				Namespace: existingCell.Namespace,
				Name:      existingCell.Name,
				UID:       existingCell.UID,
			}))
		}).Should(Succeed())

		cell := &v1alpha1.Cell{
			ObjectMeta: metav1.ObjectMeta{Namespace: defaultNamespace, GenerateName: "waiting-cell-"},
			Spec:       v1alpha1.CellSpec{NodeRef: v1alpha1.LocalObjectReference{Name: node.Name}},
		}
		Expect(k8sClient.Create(ctx, cell)).To(Succeed())
		DeferCleanup(k8sClient.Delete, cell)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cell), cell)).To(Succeed())
			g.Expect(cell.Status.Phase).To(Equal(v1alpha1.CellPending))
			g.Expect(meta.FindStatusCondition(cell.Status.Conditions, v1alpha1.CellConditionTypeBound)).To(And(
				HaveField("Status", metav1.ConditionFalse),
				HaveField("Reason", "NodeAlreadyBound"),
			))
		}).Should(Succeed())
	})

	It("should reject changing the cell node reference", func(ctx SpecContext) {
		cell := &v1alpha1.Cell{
			ObjectMeta: metav1.ObjectMeta{Namespace: defaultNamespace, GenerateName: "cell-"},
			Spec:       v1alpha1.CellSpec{NodeRef: v1alpha1.LocalObjectReference{Name: node.Name}},
		}
		Expect(k8sClient.Create(ctx, cell)).To(Succeed())
		DeferCleanup(k8sClient.Delete, cell)

		cell.Spec.NodeRef.Name = "another-node"
		Expect(k8sClient.Update(ctx, cell)).NotTo(Succeed())
	})
})
