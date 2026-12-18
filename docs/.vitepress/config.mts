import { withMermaid } from 'vitepress-plugin-mermaid'
import { fileURLToPath, URL } from 'node:url'

const repository = 'https://github.com/ironcore-dev/fabric'
const logo = 'https://raw.githubusercontent.com/ironcore-dev/ironcore/refs/heads/main/docs/assets/logo_borderless.svg'

export default withMermaid({
  title: 'Fabric',
  description: 'Immutable, declarative network configuration',
  base: '/fabric/',
  head: [['link', { rel: 'icon', href: logo }]],
  vite: {
    // Disable Vite's /__open-in-editor endpoint: unused by docs and, on a
    // Windows host, a UNC "file" param leaks an NTLM hash via SMB (CVE-2025-30208 class).
    plugins: [
      {
        name: 'disable-open-in-editor',
        configureServer(server) {
          // Runs before Vite's own /__open-in-editor middleware, so any
          // request to that path is refused regardless of the base prefix.
          server.middlewares.use((req, res, next) => {
            if ((req.url || '').includes('/__open-in-editor')) {
              res.statusCode = 403
              res.end()
              return
            }
            next()
          })
        }
      }
    ],
    resolve: {
      alias: [
        {
          // Use the same IronCore funding footer as SONiC Operator.
          find: /^.*\/VPFooter\.vue$/,
          replacement: fileURLToPath(
            new URL('./theme/components/VPFooter.vue', import.meta.url)
          )
        }
      ]
    }
  },
  themeConfig: {
    nav: [
      { text: 'Home', link: '/' },
      { text: 'Documentation', link: '/concepts/overview' },
      { text: 'Quickstart', link: '/quickstart' },
      { text: 'IronCore Documentation', link: 'https://ironcore-dev.github.io' }
    ],
    editLink: {
      pattern: `${repository}/blob/main/docs/:path`,
      text: 'Edit this page on GitHub'
    },
    logo: { src: logo, width: 24, height: 24 },
    search: { provider: 'local' },
    sidebar: [
      {
        items: [
          { text: 'Quickstart', link: '/quickstart' },
          {
            text: 'Installation',
            collapsed: true,
            items: [{ text: 'Kustomize', link: '/installation/kustomize' }]
          },
          { text: 'Architecture', link: '/architecture' },
          { text: 'API Reference', link: '/api-reference/api' }
        ]
      },
      {
        text: 'Concepts',
        collapsed: false,
        items: [
          { text: 'Overview', link: '/concepts/overview' },
          { text: 'Cell lifecycle', link: '/concepts/cell-lifecycle' }
        ]
      },
      {
        text: 'Usage',
        collapsed: false,
        items: [
          { text: 'SONiC switch onboarding', link: '/sonic-switch-onboarding' },
          { text: 'SONiC Fabriclet and backends', link: '/usage/sonic-backends' },
          { text: 'Read a leaf Cell', link: '/usage/leaf-example' },
          { text: 'Troubleshooting', link: '/usage/troubleshooting' }
        ]
      },
      {
        text: 'Developer Guide',
        collapsed: false,
        items: [
          { text: 'Code map', link: '/development/code-map' },
          { text: 'Documentation', link: '/development/dev-docs' }
        ]
      }
    ],
    socialLinks: [{ icon: 'github', link: repository }]
  }
})
