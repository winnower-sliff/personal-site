<script setup lang="ts">
const config = useRuntimeConfig()
const baseURL = import.meta.server ? config.apiBase : config.public.apiBase

const { data: health, error } = await useFetch<{ status: string; service: string }>('/health', {
  baseURL,
})
</script>

<template>
  <UContainer class="py-20">
    <div class="mx-auto max-w-3xl text-center">
      <h1 class="text-4xl font-extrabold tracking-tight text-highlighted sm:text-6xl">
        {{ config.public.siteName }}
      </h1>
      <p class="mt-6 text-lg text-muted">
        个人网站 · 正在搭建中
      </p>

      <div class="mt-10 flex items-center justify-center gap-3">
        <UBadge
          :color="health?.status === 'ok' ? 'success' : 'error'"
          :label="health?.status === 'ok' ? '后端已连通' : '后端未连通'"
        />
        <span class="text-sm text-muted">{{ health?.service }}</span>
      </div>

      <div v-if="error" class="mt-4 text-sm text-error">
        {{ error.message }}
      </div>
    </div>
  </UContainer>
</template>
