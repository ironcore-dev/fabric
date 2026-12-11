# Developing the documentation

The Fabric docs use VitePress and the same IronCore theme as SONiC Operator. Keep pages under `docs/` and update `docs/.vitepress/config.mts` when navigation changes. Mermaid diagrams can be written in fenced `mermaid` blocks.

Use Node.js 24 and start the live-reloading server from the repository root:

```sh
make startdocs
```

The target installs dependencies on first use and after the package manifests
change. To use a different port, run `make startdocs DOCS_PORT=5174`. Docker is
not required.

If you prefer npm directly, these commands still work:

```sh
npm ci
npm run docs:dev
npm run docs:build
npm run docs:preview
```

Open the loopback URL printed by VitePress, including its `/fabric/` path. The default development URL is `http://localhost:5173/fabric/`. The production build is written to `docs/.vitepress/dist/`, which is not checked in.

The build validates internal Markdown links. Before handing over an edit, check the page in the preview and verify its navigation and any diagrams. There is no publishing workflow in this local implementation.
