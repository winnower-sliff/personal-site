<script setup lang="ts">
const route = useRoute()
const links = [
  { label: '首页', to: '/' },
  { label: '博客', to: '/blog' },
  { label: '归档', to: '/archive' },
  { label: '标签', to: '/tags' },
  { label: '项目', to: '/projects' },
  { label: '友链', to: '/links' },
  { label: '关于', to: '/about' },
]

const colorMode = useColorMode()
const isDark = computed({
  get: () => colorMode.value === 'dark',
  set: (v) => { colorMode.preference = v ? 'dark' : 'light' },
})

const mobileOpen = ref(false)
</script>

<template>
  <header class="sticky top-0 z-50 border-b border-default bg-default/80 backdrop-blur">
    <UContainer class="flex h-16 items-center justify-between">
      <div class="flex items-center gap-1">
        <UButton
          icon="i-lucide-menu"
          color="neutral"
          variant="ghost"
          class="md:hidden"
          aria-label="打开菜单"
          @click="mobileOpen = true"
        />
        <NuxtLink to="/" class="text-lg font-bold text-primary">
          Personal Site
        </NuxtLink>
      </div>

      <nav class="hidden items-center gap-1 md:flex">
        <UButton
          v-for="link in links"
          :key="link.to"
          :to="link.to"
          :variant="route.path === link.to ? 'soft' : 'ghost'"
          color="neutral"
        >
          {{ link.label }}
        </UButton>
      </nav>

      <ClientOnly>
        <UButton
          :icon="isDark ? 'i-lucide-moon' : 'i-lucide-sun'"
          color="neutral"
          variant="ghost"
          @click="isDark = !isDark"
        />
        <template #fallback>
          <div class="size-8" />
        </template>
      </ClientOnly>
    </UContainer>

    <USlideover v-model:open="mobileOpen" title="导航" side="right">
      <template #body>
        <nav class="flex flex-col gap-1">
          <UButton
            v-for="link in links"
            :key="link.to"
            :to="link.to"
            :variant="route.path === link.to ? 'soft' : 'ghost'"
            color="neutral"
            class="w-full justify-start"
            @click="mobileOpen = false"
          >
            {{ link.label }}
          </UButton>
        </nav>
      </template>
    </USlideover>
  </header>
</template>
