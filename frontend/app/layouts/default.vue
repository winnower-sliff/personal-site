<script setup lang="ts">
const route = useRoute()
const isHome = computed(() => route.path === '/')
</script>

<template>
  <div
    class="relative min-h-screen bg-cover bg-center bg-no-repeat bg-scroll md:bg-fixed text-default"
    style="background-image: url(/hero-bg.jpg)"
  >
    <div class="pointer-events-none absolute inset-0 bg-default/85" />
    <div
      class="relative z-10 flex flex-col"
      :class="isHome ? 'h-dvh overflow-hidden' : 'min-h-screen'"
    >
      <AppHeader />
      <main class="flex-1">
        <slot />
      </main>
    </div>
  </div>
</template>
