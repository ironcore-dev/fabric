---
layout: home

hero:
  name: "Fabric"
  text: "Declarative Network Configuration"
  tagline: "Manage switch configuration as Kubernetes resources and apply it through a vendor-specific runtime"
  image:
    src: https://raw.githubusercontent.com/ironcore-dev/ironcore/refs/heads/main/docs/assets/logo_borderless.svg
    alt: IronCore
  actions:
    - theme: brand
      text: Getting started
      link: /quickstart
    - theme: alt
      text: API Reference
      link: /api-reference/api

features:
  - title: Kubernetes-native resources
    details: Describe network nodes, their interfaces, and the configuration assigned to each node with Kubernetes custom resources.
    link: /concepts/overview
  - title: Immutable configuration lifecycle
    details: Bind one Cell to a Node at a time and replace the Cell when its configuration changes.
    link: /architecture
  - title: Vendor-specific runtimes
    details: Use a Fabriclet and a provider runtime to reconcile configuration on each switch, including SONiC.
    link: /sonic-switch-onboarding
---
