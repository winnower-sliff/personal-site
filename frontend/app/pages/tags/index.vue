<script setup lang="ts">
const base = useApiBase()
const { data } = await useFetch<ApiResponse<{ list: Tag[] }>>('/tags', { baseURL: base })
const tags = computed(() => data.value?.data.list ?? [])

const maxCount = computed(() => Math.max(1, ...tags.value.map((t) => t.count ?? 0)))
const sizeClass = (count = 0) => {
  const r = count / maxCount.value
  if (r > 0.75) return 'text-2xl'
  if (r > 0.5) return 'text-xl'
  if (r > 0.25) return 'text-lg'
  return 'text-sm'
}

useHead({ title: '标签' })
</script>

<template>
  <UContainer class="py-12">
    <h1 class="text-3xl font-bold text-highlighted">标签</h1>
    <p class="mt-2 text-muted">共 {{ tags.length }} 个标签</p>

    <div v-if="tags.length" class="mt-8 flex flex-wrap items-baseline gap-3">
      <NuxtLink
        v-for="t in tags"
        :key="t.id"
        :to="`/blog?tag=${t.slug}`"
        class="inline-flex items-baseline gap-1 rounded-md px-2.5 py-1 text-muted transition hover:bg-elevated hover:text-primary"
        :class="sizeClass(t.count)"
      >
        <span class="font-medium">{{ t.name }}</span>
        <span class="text-xs opacity-60">{{ t.count ?? 0 }}</span>
      </NuxtLink>
    </div>
    <p v-else class="py-16 text-center text-muted">暂无标签</p>
  </UContainer>
</template>
