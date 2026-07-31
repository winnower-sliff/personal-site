<script setup lang="ts">
const route = useRoute()
const links = [
  { label: '首页', to: '/', en: 'HOME', icon: 'i-lucide-home' },
  { label: '文章', to: '/blog', en: 'BLOG', icon: 'i-lucide-book-open' },
  { label: '关于', to: '/about', en: 'ABOUT', icon: 'i-lucide-user' },
]

const isActive = (to: string) => (to === '/' ? route.path === '/' : route.path.startsWith(to))

const mobileOpen = ref(false)

const clock = ref('--:--:--')
let timer: ReturnType<typeof setInterval> | null = null
onMounted(() => {
  const tick = () => {
    const d = new Date()
    const p = (n: number) => String(n).padStart(2, '0')
    clock.value = `${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
  }
  tick()
  timer = setInterval(tick, 1000)
})
onUnmounted(() => { if (timer) clearInterval(timer) })

useHead({
  link: [
    { rel: 'preconnect', href: 'https://fonts.googleapis.com' },
    { rel: 'preconnect', href: 'https://fonts.gstatic.com', crossorigin: '' },
    {
      rel: 'stylesheet',
      href: 'https://fonts.googleapis.com/css2?family=Share+Tech+Mono&family=VT323&display=swap',
    },
  ],
})
</script>

<template>
  <header class="sg-app">
    <div class="warm" aria-hidden="true" />
    <div class="inner">
      <NuxtLink to="/" class="brand">
        <span class="prompt">
          <span class="user">phonewave</span><span class="at">@</span><span class="host">lab</span><span class="sep">:</span><span class="path">~</span><span class="dollar">$</span>
        </span>
        <span class="cursor" aria-hidden="true">_</span>
      </NuxtLink>

      <nav class="nav">
        <NuxtLink
          v-for="l in links"
          :key="l.to"
          :to="l.to"
          class="nav-item"
          :class="{ active: isActive(l.to) }"
        >
          <span class="nav-cn">{{ l.label }}</span>
          <span class="nav-en">{{ l.en }}</span>
        </NuxtLink>
      </nav>

      <div class="clock">
        <span class="clock-label">LOCAL TIME</span>
        <span class="clock-value">{{ clock }}</span>
      </div>

      <UButton
        icon="i-lucide-menu"
        color="neutral"
        variant="ghost"
        class="menu-btn"
        aria-label="打开菜单"
        @click="mobileOpen = true"
      />
    </div>

    <USlideover v-model:open="mobileOpen" title="导航" side="right">
      <template #body>
        <nav class="drawer-nav">
          <NuxtLink
            v-for="l in links"
            :key="l.to"
            :to="l.to"
            class="drawer-item"
            :class="{ active: isActive(l.to) }"
            @click="mobileOpen = false"
          >
            <UIcon :name="l.icon" />
            <span>{{ l.label }}</span>
          </NuxtLink>
        </nav>
      </template>
    </USlideover>
  </header>
</template>

<style scoped>
.sg-app {
  --glass: rgba(255, 250, 238, 0.82);
  --gold: #d99017;
  --gold-br: #f0b429;
  --brown: #5f3d1a;
  --brown-soft: #9a7348;
  --line: #e6cf9f;
  --red: #c0392b;
  --red-br: #e74c3c;
  position: sticky;
  top: 0;
  z-index: 50;
  font-family: 'Share Tech Mono', ui-monospace, 'Cascadia Code', Consolas, monospace;
  background: var(--glass);
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
  border-bottom: 1px solid var(--line);
  box-shadow: 0 2px 20px rgba(120, 80, 20, 0.1);
  overflow: hidden;
  color: var(--brown);
}

.warm {
  position: absolute;
  inset: 0;
  pointer-events: none;
  background: linear-gradient(90deg, transparent, rgba(240, 180, 41, 0.16), transparent);
  animation: sg-warm 6s ease-in-out infinite;
}
@keyframes sg-warm {
  0%, 100% { transform: translateX(-35%); }
  50% { transform: translateX(35%); }
}

.inner {
  position: relative;
  z-index: 2;
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 0 1.25rem;
  height: 4rem;
}

.brand { display: flex; align-items: center; gap: 0.3rem; text-decoration: none;
  font-family: 'VT323', 'Share Tech Mono', monospace; font-size: 1.6rem; line-height: 1; }
.prompt { color: var(--brown); }
.user, .host { color: var(--gold); }
.at, .sep { color: var(--brown-soft); }
.path { color: var(--brown); }
.dollar { color: var(--red); margin-left: 0.25rem; }
.cursor { color: var(--red); animation: sg-blink 1s steps(1) infinite; }
@keyframes sg-blink {
  0%, 50% { opacity: 1; }
  50.01%, 100% { opacity: 0; }
}

.nav { display: none; gap: 0.25rem; margin-left: auto; }
.nav-item {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.1rem;
  padding: 0.3rem 0.85rem;
  text-decoration: none;
  cursor: pointer;
  color: var(--brown);
  border: 1px solid transparent;
  border-radius: 4px;
  transition: color 0.2s, border-color 0.2s, background 0.2s, transform 0.15s;
}
.nav-cn { font-size: 0.95rem; letter-spacing: 0.05em; }
.nav-en { font-size: 0.58rem; letter-spacing: 0.2em; color: var(--brown-soft); transition: color 0.2s; }

.nav-item:hover {
  background: rgba(240, 180, 41, 0.14);
  border-color: rgba(217, 144, 23, 0.4);
  text-shadow: 1px 0 rgba(192, 57, 43, 0.4), -1px 0 rgba(217, 144, 23, 0.3);
  transform: translateY(-1px);
}
.nav-item.active {
  color: var(--red);
  background: rgba(192, 57, 43, 0.08);
  border-color: rgba(192, 57, 43, 0.3);
}
.nav-item.active::after {
  content: '';
  position: absolute;
  left: 10%;
  right: 10%;
  bottom: 2px;
  height: 2px;
  background: var(--red);
  box-shadow: 0 0 6px rgba(192, 57, 43, 0.4);
}
.nav-item.active .nav-en { color: var(--red-br); }

.clock { display: flex; flex-direction: column; align-items: flex-end; line-height: 1.05; padding-right: 0.9rem; margin-left: auto; border-right: 1px solid var(--line); }
.clock-label { font-size: 0.58rem; letter-spacing: 0.2em; color: var(--brown-soft); }
.clock-value { font-family: 'VT323', monospace; font-size: 1.5rem; color: var(--gold); letter-spacing: 0.05em; }

.menu-btn { color: var(--brown) !important; margin-left: 0.5rem; }

.drawer-nav { display: flex; flex-direction: column; gap: 0.25rem; font-family: 'Share Tech Mono', monospace; }
.drawer-item {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 0.75rem;
  color: var(--brown);
  text-decoration: none;
  border: 1px solid transparent;
  border-radius: 4px;
  transition: background 0.2s, color 0.2s;
}
.drawer-item:hover { background: rgba(240, 180, 41, 0.14); }
.drawer-item.active { color: var(--red); background: rgba(192, 57, 43, 0.08); border-color: rgba(192, 57, 43, 0.3); }

@media (orientation: landscape) {
  .nav { display: flex; }
  .clock { margin-left: 0; padding-right: 0; padding-left: 0.9rem; border-right: none; border-left: 1px solid var(--line); }
  .menu-btn { display: none; }
}

@media (orientation: portrait) {
  .brand { font-size: 1.25rem; }
  .clock { padding-right: 0.6rem; }
  .clock-label { font-size: 0.5rem; }
  .clock-value { font-size: 1.1rem; }
}
</style>
