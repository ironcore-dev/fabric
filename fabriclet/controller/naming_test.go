// SPDX-FileCopyrightText: SAP SE or an SAP affiliate company and IronCore contributors
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"context"
	"strings"
	"testing"

	"github.com/ironcore-dev/fabric/sonic"
)

const (
	testNode        = "leaf-01"
	testEthernet0   = "Ethernet0"
	testEthernet112 = "Ethernet112"
)

func TestInterfaceName(t *testing.T) {
	for _, test := range []struct {
		node, port string
		want       string
		wantErr    bool
	}{
		{node: testNode, port: testEthernet112, want: testNode + "-ethernet112"},
		{node: testNode, port: testEthernet0, want: testNode + "-ethernet0"},
		{node: testNode, port: "ethernet0", want: testNode + "-ethernet0"},
		{node: "leaf-01.example.org", port: testEthernet0, want: "leaf-01.example.org-ethernet0"},
		{node: testNode, port: "Ethernet1/1", want: "leaf-01-ethernet1-1"},
		{node: testNode, port: "_Eth0_", want: "leaf-01-eth0"},
		{node: testNode, port: "", wantErr: true},
		{node: testNode, port: "/", wantErr: true},
		{node: "Leaf-01", port: testEthernet0, wantErr: true},
		{node: testNode, port: strings.Repeat("a", 250), wantErr: true},
	} {
		got, err := InterfaceName(test.node, test.port)
		if test.wantErr {
			if err == nil {
				t.Errorf("InterfaceName(%q, %q) = %q, want error", test.node, test.port, got)
			}
			continue
		}
		if err != nil || got != test.want {
			t.Errorf("InterfaceName(%q, %q) = %q, %v, want %q", test.node, test.port, got, err, test.want)
		}
	}
}

func TestResolveInterfaces(t *testing.T) {
	ctx := context.Background()
	rt := sonic.NewConfigDBRuntime("127.0.0.1:0")

	got, err := ResolveInterfaces(ctx, rt, testNode, []string{testEthernet112, testEthernet0, testEthernet112})
	if err != nil {
		t.Fatalf("ResolveInterfaces: %v", err)
	}
	want := []InitInterfaceOptions{
		{Name: testNode + "-ethernet112", Handle: "sonic://Ethernet112"},
		{Name: testNode + "-ethernet0", Handle: "sonic://Ethernet0"},
	}
	if len(got) != len(want) {
		t.Fatalf("ResolveInterfaces = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("ResolveInterfaces[%d] = %v, want %v", i, got[i], want[i])
		}
	}

	other, err := ResolveInterfaces(ctx, rt, "leaf-02", []string{testEthernet112})
	if err != nil {
		t.Fatalf("ResolveInterfaces: %v", err)
	}
	if len(other) != 1 || other[0].Name != "leaf-02-ethernet112" || other[0].Handle != "sonic://Ethernet112" {
		t.Errorf("ResolveInterfaces for second node = %v", other)
	}

	if _, err := ResolveInterfaces(ctx, rt, testNode, []string{"Ethernet1", "ethernet1"}); err == nil {
		t.Error("ResolveInterfaces with colliding ports succeeded, want error")
	}
}
