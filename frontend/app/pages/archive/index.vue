<script setup lang="ts">
const base = useApiBase()
const { data } = await useFetch<ApiResponse<{ list: ArchiveItem[] }>>('/archive', { baseURL: base })
const items = computed(() => data.value?.data.list ?? [])

const groups = computed(() => {
  const map = new Map<number, ArchiveItem[]>()
  for (const p of items.value) {
    const year = p.publishedAt ? new Date(p.publishedAt).getFullYear() : 0
    if (!map.has(year)) map.set(year, [])
    map.get(year)!.push(p)
  }
  return [...map.entries()].sort((a, b) => b[0] - a[0])
})

useHead({ title: '归档' })
</script>

<template>
  <UContainer class="py-12">
    <h1 class="text-3xl font-bold text-highlighted">归档</h1>
    <p class="mt-2 text-muted">共 {{ items.length }} 篇文章</p>

    <div v-if="items.length" class="mt-8 space-y-10">
      <div v-for="[year, list] in groups" :key="year">
        <h2 class="mb-4 flex items-baseline gap-2 text-xl font-bold text-highlighted">
          <span>{{ year }}</span>
          <span class="text-sm font-normal text-muted">{{ list.length }} 篇</span>
        </h2>
        <ul class="space-y-3 border-l border-default pl-6">
          <li v-for="p in list" :key="p.id" class="relative">
            <span class="absolute -left-[1.65rem] top-2.5 size-2 rounded-full bg-primary"></span>
            <NuxtLink :to="`/blog/${p.slug}`" class="group flex flex-wrap items-baseline gap-x-3 gap-y-1">
              <span class="text-xs text-muted">{{ p.publishedAt ? formatDate(p.publishedAt).slice(5) : '' }}</span>
              <span class="font-medium text-highlighted group-hover:text-primary">{{ p.title }}</span>
              <UBadge v-if="p.category" color="neutral" variant="subtle" size="sm">{{ p.category }}</UBadge>
            </NuxtLink>
          </li>
        </ul>
      </div>
    </div>
    <p v-else class="py-16 text-center text-muted">暂无文章</p>
  </UContainer>
</template>
