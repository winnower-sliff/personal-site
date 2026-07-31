<script setup lang="ts">
const base = useApiBase()
const { data } = await useFetch<ApiResponse<{ list: Link[] }>>('/links', { baseURL: base })
const links = computed(() => data.value?.data.list ?? [])
useHead({ title: '友链' })
</script>

<template>
  <UContainer class="py-12">
    <h1 class="text-3xl font-bold text-highlighted">友情链接</h1>
    <p class="mt-2 text-muted">共 {{ links.length }} 个链接</p>

    <div v-if="links.length" class="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      <NuxtLink v-for="l in links" :key="l.id" :to="l.url" target="_blank" class="block">
        <UCard class="h-full transition hover:ring-2 hover:ring-primary">
          <div class="flex items-center gap-3">
            <img
              v-if="l.logo"
              :src="l.logo"
              :alt="l.name"
              class="size-10 shrink-0 rounded object-contain"
            />
            <div v-else class="flex size-10 shrink-0 items-center justify-center rounded bg-elevated text-muted">
              <UIcon name="i-lucide-link" class="size-5" />
            </div>
            <div class="min-w-0">
              <div class="truncate font-medium text-highlighted">{{ l.name }}</div>
              <div v-if="l.description" class="truncate text-sm text-muted">{{ l.description }}</div>
            </div>
          </div>
        </UCard>
      </NuxtLink>
    </div>
    <p v-else class="py-16 text-center text-muted">暂无友链</p>
  </UContainer>
</template>
