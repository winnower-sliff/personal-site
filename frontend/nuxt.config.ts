export default defineNuxtConfig({
  compatibilityDate: '2025-07-29',
  devtools: { enabled: true },

  modules: ['@nuxt/ui', '@vueuse/nuxt'],

  css: ['~/assets/css/main.css'],

  colorMode: {
    preference: 'light',
    fallback: 'light',
  },

  runtimeConfig: {
    apiBase: process.env.NUXT_API_BASE || 'http://127.0.0.1:8080/api',
    public: {
      apiBase: process.env.NUXT_PUBLIC_API_BASE || (process.env.NODE_ENV === 'production' ? '/api' : 'http://127.0.0.1:8080/api'),
      siteUrl: process.env.NUXT_PUBLIC_SITE_URL || 'http://localhost',
      siteName: process.env.NUXT_PUBLIC_SITE_NAME || 'Personal Site',
    },
  },

  app: {
    head: {
      htmlAttrs: { lang: 'zh-CN' },
      title: 'Personal Site',
      meta: [
        { charset: 'utf-8' },
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
      ],
    },
  },

  routeRules: {
    '/admin/**': { ssr: false },
  },

  fonts: {
    providers: {
      google: false,
      googleicons: false,
      googlematerialsymbols: false,
      bunny: false,
      fontshare: false,
      fontsource: false,
    },
  },

  icon: {
    clientBundle: {
      scan: true,
    },
  },
})
