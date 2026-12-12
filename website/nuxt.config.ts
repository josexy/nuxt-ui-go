import catalog from './app/data/catalog.json'

const baseURL = process.env.NUXT_APP_BASE_URL || '/'
export default defineNuxtConfig({
  compatibilityDate: '2026-11-02',
  devtools: { enabled: false },
  modules: ['@nuxt/ui', '@nuxtjs/i18n', '@nuxt/content'],
  css: ['~/assets/main.css'],
  app: {
    baseURL,
    head: { title: 'NuxtUI Go' }
  },
  ui: { fonts: false },
  content: { experimental: { sqliteConnector: 'native' } },
  icon: {
    // The navigation icon comes from a TypeScript composable outside the template scan.
    clientBundle: { scan: true, icons: ['lucide:layout-grid'] },
    serverBundle: { collections: ['lucide'] }
  },
  i18n: {
    defaultLocale: 'zh',
    strategy: 'prefix_except_default',
    detectBrowserLanguage: false,
    locales: [
      { code: 'zh', language: 'zh-Hans', name: '简体中文', file: 'zh.json' },
      { code: 'en', language: 'en', name: 'English', file: 'en.json' }
    ]
  },
  nitro: {
    prerender: {
      routes: [
        '/',
        '/en',
        ...catalog.components.flatMap(c => [`/components/${c.id}`, `/en/components/${c.id}`])
      ],
      crawlLinks: true
    },
    output: { publicDir: '.output/public' }
  },
  typescript: { strict: true }
})
