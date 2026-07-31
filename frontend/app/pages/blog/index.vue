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

const heroPost = computed(() => {
  if (view.value !== 'list') return null
  if (page.value !== 1 || category.value || tag.value || q.value) return null
  const first = posts.value[0]
  return first && first.isTop ? first : null
})
const restPosts = computed(() => (heroPost.value ? posts.value.slice(1) : posts.value))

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
  <UContainer class="py-10 md:py-14">
    <!-- 终端风标题 + 视图切换 -->
    <div class="page-head">
      <h1 class="page-title font-term">
        <span class="prompt">&gt;</span>
        <span>blog</span>
        <span class="caret" aria-hidden="true">_</span>
        <span class="title-sub font-term">— 文章索引</span>
      </h1>
      <div class="tabs font-term">
        <button class="tab" :class="{ active: view === 'list' }" @click="switchView('list')">
          <UIcon name="i-lucide-list" /> 列表
        </button>
        <button class="tab" :class="{ active: view === 'archive' }" @click="switchView('archive')">
          <UIcon name="i-lucide-history" /> 归档
        </button>
      </div>
    </div>

    <!-- 列表视图 -->
    <div v-if="view === 'list'" class="mt-8">
      <!-- 筛选区 -->
      <div class="filter-panel">
        <div class="search-wrap">
          <span class="search-prefix font-term">$</span>
          <input
            v-model="keyword"
            type="text"
            class="search-input font-term"
            placeholder="search posts..."
            aria-label="搜索文章"
          />
        </div>

        <div v-if="catsData?.data.list?.length" class="chip-row">
          <span class="row-label font-term">category ›</span>
          <button class="chip-filter" :class="{ on: !category }" @click="filterCategory('')">全部</button>
          <button
            v-for="c in catsData.data.list"
            :key="c.id"
            class="chip-filter"
            :class="{ on: category === c.slug }"
            @click="filterCategory(c.slug)"
          >{{ c.name }}</button>
        </div>

        <div v-if="tagsData?.data.list?.length" class="chip-row">
          <span class="row-label font-term">tags ›</span>
          <button
            v-for="t in tagsData.data.list"
            :key="t.id"
            class="chip-filter tag"
            :class="{ on: tag === t.slug }"
            @click="filterTag(t.slug)"
          >
            #{{ t.name }}<span v-if="t.count" class="count">{{ t.count }}</span>
          </button>
        </div>
      </div>

      <!-- Hero 置顶 -->
      <div v-if="heroPost" class="mt-8">
        <BlogCard :post="heroPost" variant="hero" />
      </div>

      <!-- 卡片网格 -->
      <div v-if="restPosts.length" class="mt-6 grid gap-6 sm:grid-cols-2">
        <BlogCard v-for="p in restPosts" :key="p.id" :post="p" />
      </div>
      <p v-else-if="!heroPost" class="empty font-term">
        <span class="bracket">[</span> NO ENTRIES <span class="bracket">]</span>
        <span class="empty-hint">{{ q ? '未匹配到文章' : '暂无文章' }}</span>
      </p>

      <div v-if="total > pageSize" class="mt-12 flex justify-center">
        <UPagination v-model:page="page" :total="total" :items-per-page="pageSize" />
      </div>
    </div>

    <!-- 归档视图 -->
    <div v-else class="mt-10">
      <div v-if="archiveGroups.length" class="space-y-12">
        <div v-for="[year, list] in archiveGroups" :key="year">
          <h2 class="archive-year font-term-display">
            <span class="year-num">{{ year }}</span>
            <span class="year-count font-term">{{ list.length }} 篇</span>
          </h2>
          <ul class="timeline">
            <li v-for="p in list" :key="p.id" class="tl-item">
              <span class="tl-dot" />
              <NuxtLink :to="`/blog/${p.slug}`" class="tl-link">
                <span class="tl-date font-term">{{ p.publishedAt ? formatDate(p.publishedAt).slice(5) : '--/--' }}</span>
                <span class="tl-title">{{ p.title }}</span>
                <span v-if="p.category" class="tl-cat font-term">{{ p.category }}</span>
              </NuxtLink>
            </li>
          </ul>
        </div>
      </div>
      <p v-else class="empty font-term">
        <span class="bracket">[</span> NO ENTRIES <span class="bracket">]</span>
      </p>
    </div>
  </UContainer>
</template>

<style scoped>
.page-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding-bottom: 1rem;
  border-bottom: 1px dashed var(--term-line);
}
.page-title {
  display: flex;
  align-items: baseline;
  gap: 0.4rem;
  font-size: 1.9rem;
  font-weight: 700;
  color: var(--ui-text-highlighted);
  letter-spacing: 0.03em;
}
.prompt { color: var(--term-gold); }
.caret { color: var(--term-red); animation: term-blink 1s steps(1) infinite; }
.title-sub { font-size: 0.95rem; color: var(--term-brown-soft); letter-spacing: 0.08em; }
@keyframes term-blink { 0%, 50% { opacity: 1; } 50.01%, 100% { opacity: 0; } }

.tabs { display: flex; gap: 0.3rem; }
.tab {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  font-size: 0.8rem;
  letter-spacing: 0.06em;
  padding: 0.35rem 0.7rem;
  color: var(--term-brown);
  background: transparent;
  border: 1px solid var(--term-line);
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.18s ease;
}
.tab:hover { background: rgba(240, 180, 41, 0.12); color: var(--term-gold); }
.tab.active {
  color: #fff;
  background: var(--term-gold);
  border-color: var(--term-gold);
}

/* 筛选区 */
.filter-panel {
  display: flex;
  flex-direction: column;
  gap: 0.9rem;
  padding: 1rem 1.1rem;
  background: var(--term-glass);
  border: 1px solid var(--term-line);
  border-radius: 6px;
}
.search-wrap {
  position: relative;
  display: flex;
  align-items: center;
}
.search-prefix {
  position: absolute;
  left: 0.85rem;
  color: var(--term-gold);
  font-size: 1rem;
  pointer-events: none;
}
.search-input {
  width: 100%;
  padding: 0.65rem 1rem 0.65rem 2.2rem;
  font-size: 0.92rem;
  color: var(--ui-text-highlighted);
  background: rgba(255, 250, 238, 0.6);
  border: 1px solid var(--term-line);
  border-radius: 5px;
  outline: none;
  transition: border-color 0.18s ease, box-shadow 0.18s ease;
}
.search-input::placeholder { color: var(--term-brown-soft); opacity: 0.7; }
.search-input:focus {
  border-color: var(--term-gold);
  box-shadow: 0 0 0 3px rgba(217, 144, 23, 0.15);
}

.chip-row { display: flex; flex-wrap: wrap; align-items: center; gap: 0.45rem; }
.row-label { font-size: 0.7rem; color: var(--term-brown-soft); letter-spacing: 0.1em; margin-right: 0.2rem; }
.chip-filter {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  font-size: 0.78rem;
  padding: 0.28rem 0.65rem;
  color: var(--term-brown);
  background: transparent;
  border: 1px solid var(--term-line);
  border-radius: 999px;
  cursor: pointer;
  transition: all 0.16s ease;
}
.chip-filter .count { font-size: 0.65rem; opacity: 0.6; }
.chip-filter:hover { border-color: var(--term-gold); color: var(--term-gold); }
.chip-filter.on {
  color: #fff;
  background: var(--term-gold);
  border-color: var(--term-gold);
}
.chip-filter.tag.on { background: var(--term-red); border-color: var(--term-red); }

/* 空状态 */
.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.4rem;
  padding: 4rem 1rem;
  font-size: 1rem;
  letter-spacing: 0.18em;
  color: var(--term-brown-soft);
}
.empty .bracket { color: var(--term-gold); }
.empty-hint { font-size: 0.78rem; letter-spacing: 0.04em; opacity: 0.7; }

/* 归档时间线 */
.archive-year {
  display: flex;
  align-items: baseline;
  gap: 0.7rem;
}
.year-num {
  font-size: 2.6rem;
  line-height: 1;
  color: var(--term-gold);
  text-shadow: 0 2px 0 rgba(95, 61, 26, 0.15);
}
.year-count { font-size: 0.8rem; color: var(--term-brown-soft); letter-spacing: 0.08em; }
.timeline {
  margin-top: 1rem;
  padding-left: 1.5rem;
  border-left: 2px solid var(--term-line);
}
.tl-item { position: relative; padding: 0.45rem 0; }
.tl-dot {
  position: absolute;
  left: -1.65rem;
  top: 1rem;
  width: 0.6rem;
  height: 0.6rem;
  border-radius: 999px;
  background: var(--term-gold);
  box-shadow: 0 0 0 3px var(--term-glass);
  transition: background 0.18s ease, transform 0.18s ease;
}
.tl-item:hover .tl-dot { background: var(--term-red); transform: scale(1.2); }
.tl-link {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.5rem;
  text-decoration: none;
  transition: color 0.16s ease;
}
.tl-date { font-size: 0.75rem; color: var(--term-brown-soft); }
.tl-title { font-weight: 600; color: var(--ui-text-highlighted); }
.tl-item:hover .tl-title { color: var(--term-gold); }
.tl-cat { font-size: 0.66rem; color: var(--term-red); opacity: 0.85; }
</style>
