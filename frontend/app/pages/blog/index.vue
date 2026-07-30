<script setup lang="ts">
const base = useApiBase()
const route = useRoute()
const router = useRouter()

const page = ref(Number(route.query.page) || 1)
const category = computed(() => (route.query.category as string) || '')
const tag = computed(() => (route.query.tag as string) || '')
const q = computed(() => (route.query.q as string) || '')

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

useHead({ title: '博客' })
</script>

<template>
  <UContainer class="py-12">
    <h1 class="text-3xl font-bold text-highlighted">博客</h1>

    <div class="mt-6 space-y-3">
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
        <UButton v-for="t in tagsData.data.list" :key="t.id" size="xs" color="neutral" :variant="tag === t.slug ? 'soft' : 'ghost'" @click="filterTag(t.slug)">#{{ t.name }}</UButton>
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
  </UContainer>
</template>
