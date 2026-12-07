// SPDX-FileCopyrightText: SAP SE or an SAP affiliate company and IronCore contributors
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"context"
	"fmt"
	"strings"

	"github.com/ironcore-dev/fabric/cellruntime"
	"k8s.io/apimachinery/pkg/util/validation"
)

// InterfaceName returns the name of the Interface object that represents the given port of the given node.
//
// Interfaces are cluster-scoped and provider port names (e.g. SONiC's Ethernet112) are usually not valid
// object names, so the name is derived as <node>-<port>, with the port lowercased and every character
// other than a-z and 0-9 replaced by '-'. The provider port name itself is kept in the Interface handle.
func InterfaceName(nodeName, port string) (string, error) {
	sanitized := strings.Trim(strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			return r
		case r >= 'A' && r <= 'Z':
			return r - 'A' + 'a'
		default:
			return '-'
		}
	}, port), "-")
	if sanitized == "" {
		return "", fmt.Errorf("port %q does not contain any alphanumeric characters", port)
	}

	name := nodeName + "-" + sanitized
	if errs := validation.IsDNS1123Subdomain(name); len(errs) > 0 {
		return "", fmt.Errorf("interface name %q for node %q and port %q is invalid: %s",
			name, nodeName, port, strings.Join(errs, "; "))
	}
	return name, nil
}

// ResolveInterfaces resolves the given provider ports of the given node into the Interfaces to register.
func ResolveInterfaces(
	ctx context.Context,
	rt cellruntime.Runtime,
	nodeName string,
	ports []string,
) ([]InitInterfaceOptions, error) {
	ifaces := make([]InitInterfaceOptions, 0, len(ports))
	portByName := make(map[string]string, len(ports))
	for _, port := range ports {
		name, err := InterfaceName(nodeName, port)
		if err != nil {
			return nil, err
		}
		if other, ok := portByName[name]; ok {
			if other == port {
				continue
			}
			return nil, fmt.Errorf("ports %q and %q both map to interface name %q", other, port, name)
		}
		portByName[name] = port

		id, err := rt.InterfaceID(ctx, port)
		if err != nil {
			return nil, fmt.Errorf("determining interface ID of port %s: %w", port, err)
		}
		ifaces = append(ifaces, InitInterfaceOptions{
			Name:   name,
			Handle: fmt.Sprintf("%s://%s", rt.ProviderName(), id),
		})
	}
	return ifaces, nil
}
