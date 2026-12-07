// SPDX-FileCopyrightText: SAP SE or an SAP affiliate company and IronCore contributors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"os"

	"github.com/ironcore-dev/fabric/api/v1alpha1"
	"github.com/ironcore-dev/fabric/cellruntime"
	"github.com/ironcore-dev/fabric/fabriclet/cli"
	fabricletcontroller "github.com/ironcore-dev/fabric/fabriclet/controller"
	"github.com/ironcore-dev/fabric/sonic"
	"github.com/spf13/pflag"
	"k8s.io/apimachinery/pkg/util/sets"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
)

func main() {
	var flags cli.Flags
	var name, backend, redisAddress string
	var interfaces []string

	flags.AddFlags(pflag.CommandLine)
	pflag.StringVar(&name, "name", name, "Name of the node")
	pflag.StringVar(&backend, "backend", "script", "Runtime implementation to use (script, configdb)")
	pflag.StringVar(&redisAddress, "redis-address", "127.0.0.1:6379", "SONiC Redis address used by the configdb backend")
	pflag.StringSliceVarP(&interfaces, "interface", "I", interfaces,
		"Names of the SONiC ports (e.g. Ethernet0) to register and reconcile as Interfaces")

	pflag.Parse()

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&flags.ZapOptions)))
	setupLog := ctrl.Log.WithName("setup")

	if name == "" {
		setupLog.Error(nil, "Must specify --name")
		os.Exit(1)
	}

	interfaceSet := sets.New[string]()
	for _, port := range interfaces {
		ifaceName, err := fabricletcontroller.InterfaceName(name, port)
		if err != nil {
			setupLog.Error(err, "Invalid --interface")
			os.Exit(1)
		}
		interfaceSet.Insert(ifaceName)
	}

	var prov cellruntime.Runtime
	var err error
	switch backend {
	case "script":
		prov = sonic.NewScriptRuntime()
	case "configdb":
		prov = sonic.NewConfigDBRuntime(redisAddress)
	default:
		err = fmt.Errorf("unknown backend %q", backend)
	}
	if err != nil {
		setupLog.Error(err, "Error creating sonic runtime")
		os.Exit(1)
	}

	if err := cli.Run(ctrl.SetupSignalHandler(), prov, cli.Options{
		Flags: &flags,
		Registration: &cli.RegistrationOptions{
			NodeName:   name,
			Interfaces: interfaces,
		},
		NodePredicate: func(node *v1alpha1.Node) bool {
			return node.Name == name
		},
		InterfacePredicate: func(iface *v1alpha1.Interface) bool {
			return interfaceSet.Has(iface.Name)
		},
	}); err != nil {
		setupLog.Error(err, "Error running fabriclet")
		os.Exit(1)
	}
}
