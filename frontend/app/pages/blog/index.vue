<script setup lang="ts">
const base = useApiBase()
const route = useRoute()
const router = useRouter()

const page = ref(Number(route.query.page) || 1)
const category = computed(() => (route.query.category as string) || '')
const tag = computed(() => (route.query.tag as string) || '')
const q = computed(() => (route.query.q as string) || '')
const view = computed(() => (route.query.view as string) === 'archive' ? 'archive' : 'list')

const keyword = ref(q.value)
const applySearch = useDebounceFn(() => {
  page.value = 1
  router.push({ query: { ...route.query, q: keyword.value || undefined, page: undefined } })
}, 300)
watch(keyword, () => applySearch())

const { data: catsData } = await useFetch<ApiResponse<{ list: Category[] }>>('/categories', { baseURL: base })
const { data: tagsData } = await useFetch<ApiResponse<{ list: Tag[] }>>('/tags', { baseURL: base })

const { data: postsData } = await useFetch<ApiResponse<Paginated<Post>>>('/posts', {
  baseURL: base,
  query: computed(() => ({ page: page.value, size: 10, category: category.value, tag: tag.value, q: q.value || undefined })),
})

const posts = computed(() => postsData.value?.data.list ?? [])
const total = computed(() => postsData.value?.data.total ?? 0)
const pageSize = 10

const { data: archiveData } = await useFetch<ApiResponse<{ list: ArchiveItem[] }>>('/archive', { baseURL: base })
const archiveGroups = computed(() => {
  const items = archiveData.value?.data.list ?? []
  const map = new Map<number, ArchiveItem[]>()
  for (const p of items) {
    const year = p.publishedAt ? new Date(p.publishedAt).getFullYear() : 0
    if (!map.has(year)) map.set(year, [])
    map.get(year)!.push(p)
  }
  return [...map.entries()].sort((a, b) => b[0] - a[0])
})

watch(page, (p) => {
  router.push({ query: { ...route.query, page: p > 1 ? p : undefined } })
})

const filterCategory = (slug: string) => {
  page.value = 1
  router.push({ query: { ...route.query, category: slug || undefined, page: undefined } })
}
const filterTag = (slug: string) => {
  page.value = 1
  router.push({ query: { ...route.query, tag: slug || undefined, category: undefined, page: undefined } })
}
const switchView = (v: string) => {
  router.push({ query: { ...route.query, view: v === 'list' ? undefined : v } })
}

useHead({ title: '文章' })
</script>

<template>
  <UContainer class="py-12">
    <div class="flex items-center justify-between">
      <h1 class="text-3xl font-bold text-highlighted">文章</h1>
      <div class="flex items-center gap-1">
        <UButton size="xs" :color="view === 'list' ? 'primary' : 'neutral'" :variant="view === 'list' ? 'soft' : 'ghost'" icon="i-lucide-list" @click="switchView('list')">列表</UButton>
        <UButton size="xs" :color="view === 'archive' ? 'primary' : 'neutral'" :variant="view === 'archive' ? 'soft' : 'ghost'" icon="i-lucide-history" @click="switchView('archive')">归档</UButton>
      </div>
    </div>

    <div v-if="view === 'list'" class="mt-6">
      <div class="space-y-3">
        <UInput
          v-model="keyword"
          icon="i-lucide-search"
          placeholder="搜索文章标题、摘要、正文..."
          class="w-full max-w-sm"
        />
        <div class="flex flex-wrap items-center gap-2">
          <UButton size="xs" :color="category ? 'neutral' : 'primary'" :variant="category ? 'ghost' : 'soft'" @click="filterCategory('')">全部</UButton>
          <UButton v-for="c in catsData?.data.list" :key="c.id" size="xs" :color="category === c.slug ? 'primary' : 'neutral'" :variant="category === c.slug ? 'soft' : 'ghost'" @click="filterCategory(c.slug)">{{ c.name }}</UButton>
        </div>
        <div v-if="tagsData?.data.list?.length" class="flex flex-wrap items-center gap-2">
          <UButton v-for="t in tagsData.data.list" :key="t.id" size="xs" color="neutral" :variant="tag === t.slug ? 'soft' : 'ghost'" @click="filterTag(t.slug)">
            #{{ t.name }}<span v-if="t.count" class="ml-1 opacity-60">{{ t.count }}</span>
          </UButton>
        </div>
      </div>

      <div class="mt-8 space-y-4">
        <UCard v-for="p in posts" :key="p.id">
          <NuxtLink :to="`/blog/${p.slug}`" class="block">
            <div class="flex items-start justify-between gap-4">
              <div class="min-w-0 flex-1">
                <h2 class="text-xl font-semibold text-highlighted hover:text-primary">{{ p.title }}</h2>
                <p class="mt-2 text-muted line-clamp-2">{{ p.summary }}</p>
                <div class="mt-3 flex flex-wrap items-center gap-2 text-xs text-muted">
                  <UBadge v-if="p.category" color="primary" variant="subtle">{{ p.category.name }}</UBadge>
                  <UBadge v-for="t in p.tags" :key="t.id" color="neutral" variant="subtle">#{{ t.name }}</UBadge>
                  <span>{{ formatDate(p.publishedAt) }}</span>
                  <span>· {{ p.views }} 阅读</span>
                </div>
              </div>
            </div>
          </NuxtLink>
        </UCard>
        <p v-if="!posts.length" class="py-16 text-center text-muted">{{ q ? '没有找到相关文章' : '暂无文章' }}</p>
      </div>

      <div v-if="total > pageSize" class="mt-10 flex justify-center">
        <UPagination v-model:page="page" :total="total" :items-per-page="pageSize" />
      </div>
    </div>

    <div v-else class="mt-8">
      <div v-if="archiveGroups.length" class="space-y-10">
        <div v-for="[year, list] in archiveGroups" :key="year">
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
    </div>
  </UContainer>
</template>
