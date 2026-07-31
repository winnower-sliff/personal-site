<script setup lang="ts">
const base = useApiBase()
const route = useRoute()
const slug = route.params.slug as string

const { data: postData, error } = await useFetch<ApiResponse<Post>>(`/posts/${slug}`, { baseURL: base })

if (error.value || !postData.value?.data) {
  throw createError({ statusCode: 404, statusMessage: '文章不存在', fatal: true })
}

const post = computed(() => postData.value!.data)
const html = computed(() => renderMarkdown(post.value.content || ''))
const minutes = computed(() => readingMinutes(post.value.content))

// 阅读进度
const progress = ref(0)
const onScroll = () => {
  const el = document.documentElement
  const max = el.scrollHeight - el.clientHeight
  progress.value = max > 0 ? Math.min(100, (el.scrollTop / max) * 100) : 0
}

// 文章目录
const { items: tocItems, activeId, build: buildToc, scrollTo: tocScroll } = useToc('article.prose')

onMounted(() => {
  onScroll()
  window.addEventListener('scroll', onScroll, { passive: true })
  buildToc()
})
onBeforeUnmount(() => window.removeEventListener('scroll', onScroll))

// 上下篇（复用归档数据，客户端推断）
const { data: archiveData } = await useFetch<ApiResponse<{ list: ArchiveItem[] }>>('/archive', { baseURL: base })
const neighbors = computed(() => {
  const list = archiveData.value?.data.list ?? []
  const idx = list.findIndex((p) => p.slug === slug)
  return {
    prev: idx >= 0 && idx < list.length - 1 ? list[idx + 1] : null,
    next: idx > 0 ? list[idx - 1] : null,
  }
})

useHead({
  title: () => `${post.value.title} - 博客`,
  meta: [{ name: 'description', content: () => post.value.summary }],
})
</script>

<template>
  <div>
    <!-- 阅读进度条 -->
    <div class="read-progress" :style="{ '--p': progress + '%' }">
      <div class="read-progress-bar" />
    </div>

    <UContainer class="max-w-5xl py-8 md:py-12">
      <NuxtLink to="/blog" class="back font-term">← cd ../</NuxtLink>

      <!-- 封面 Banner -->
      <div v-if="post.cover" class="banner">
        <img :src="post.cover" :alt="post.title" />
        <div class="banner-mask" />
      </div>

      <!-- 标题 + meta -->
      <header class="post-head" :class="{ 'on-banner': post.cover }">
        <h1 class="post-title">{{ post.title }}</h1>
        <div class="meta font-term">
          <template v-if="post.category">
            <span class="m-cat">{{ post.category.name }}</span><span class="sep">›</span>
          </template>
          <span v-for="t in post.tags" :key="t.id" class="m-tag">#{{ t.name }}</span>
          <span v-if="post.publishedAt" class="sep">·</span>
          <span v-if="post.publishedAt">{{ formatDate(post.publishedAt) }}</span>
          <span class="sep">·</span>
          <span>{{ post.views }} 阅读</span>
          <span class="sep">·</span>
          <span>{{ minutes }} min read</span>
        </div>
      </header>

      <!-- 正文 + 目录 -->
      <div class="content-grid">
        <article class="prose prose-primary dark:prose-invert max-w-none" v-html="html" />

        <aside v-if="tocItems.length" class="toc-wrap">
          <div class="toc">
            <div class="toc-title font-term">CONTENTS</div>
            <ul class="toc-list">
              <li
                v-for="i in tocItems"
                :key="i.id"
                class="toc-item"
                :class="[`lvl-${i.level}`, { active: activeId === i.id }]"
              >
                <button type="button" class="toc-link font-term" @click="tocScroll(i.id)">{{ i.text }}</button>
              </li>
            </ul>
          </div>
        </aside>
      </div>

      <!-- 上下篇 -->
      <nav v-if="neighbors.prev || neighbors.next" class="neighbors">
        <NuxtLink v-if="neighbors.prev" :to="`/blog/${neighbors.prev.slug}`" class="nb prev">
          <span class="nb-label font-term">← 上一篇</span>
          <span class="nb-title">{{ neighbors.prev.title }}</span>
        </NuxtLink>
        <span v-else />
        <NuxtLink v-if="neighbors.next" :to="`/blog/${neighbors.next.slug}`" class="nb next">
          <span class="nb-label font-term">下一篇 →</span>
          <span class="nb-title">{{ neighbors.next.title }}</span>
        </NuxtLink>
      </nav>

      <Comments target-type="post" :target-id="post.id" />
    </UContainer>
  </div>
</template>

<style scoped>
/* 进度条 */
.read-progress {
  position: fixed;
  top: 4rem;
  left: 0;
  right: 0;
  height: 3px;
  z-index: 40;
  background: transparent;
}
.read-progress-bar {
  height: 100%;
  width: var(--p, 0%);
  background: linear-gradient(90deg, var(--term-gold), var(--term-gold-br), var(--term-red-br));
  box-shadow: 0 0 8px rgba(217, 144, 23, 0.5);
  transition: width 0.1s linear;
}

.back {
  display: inline-block;
  font-size: 0.82rem;
  letter-spacing: 0.06em;
  color: var(--term-brown-soft);
  text-decoration: none;
  transition: color 0.16s ease;
}
.back:hover { color: var(--term-gold); }

/* Banner */
.banner {
  position: relative;
  margin-top: 0.75rem;
  height: 14rem;
  border-radius: 8px;
  overflow: hidden;
  border: 1px solid var(--term-line);
}
.banner img { width: 100%; height: 100%; object-fit: cover; }
.banner-mask {
  position: absolute;
  inset: 0;
  background: linear-gradient(to top, rgba(95, 61, 26, 0.55), transparent 55%);
}
@media (min-width: 768px) { .banner { height: 18rem; } }

/* 标题区 */
.post-head { margin-top: 1.5rem; }
.post-head.on-banner { margin-top: 1rem; }
.post-title {
  font-size: 2rem;
  font-weight: 800;
  line-height: 1.25;
  letter-spacing: -0.01em;
  color: var(--ui-text-highlighted);
}
@media (min-width: 768px) { .post-title { font-size: 2.6rem; } }

.meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.4rem;
  margin-top: 0.9rem;
  font-size: 0.78rem;
  color: var(--term-brown-soft);
}
.meta .m-cat { color: var(--term-red); }
.meta .m-tag { color: var(--term-gold); }
.meta .sep { opacity: 0.55; }

/* 正文 + 目录双栏 */
.content-grid {
  display: grid;
  grid-template-columns: 1fr;
  gap: 2.5rem;
  margin-top: 2.5rem;
}
@media (min-width: 1024px) {
  .content-grid { grid-template-columns: minmax(0, 1fr) 220px; }
}

/* prose 配色统一到琥珀主题 */
.prose :deep(h2),
.prose :deep(h3) {
  color: var(--ui-text-highlighted);
  scroll-margin-top: 90px;
}
.prose :deep(h2) { border-bottom-color: var(--term-line); }
.prose :deep(a) { color: var(--term-gold); text-decoration-color: var(--term-brown-soft); }
.prose :deep(a:hover) { color: var(--term-gold-br); }
.prose :deep(strong) { color: var(--ui-text-highlighted); }
.prose :deep(code::before),
.prose :deep(code::after) { content: ''; }
.prose :deep(pre) {
  border: 1px solid var(--term-line);
  border-radius: 6px;
}
.prose :deep(blockquote) {
  border-left-color: var(--term-gold);
  color: var(--ui-text-muted);
}

/* 目录 */
.toc-wrap { display: none; }
@media (min-width: 1024px) { .toc-wrap { display: block; } }
.toc {
  position: sticky;
  top: 5.5rem;
  max-height: calc(100vh - 7rem);
  overflow-y: auto;
  padding-left: 1rem;
  border-left: 1px solid var(--term-line);
}
.toc-title {
  font-size: 0.66rem;
  letter-spacing: 0.22em;
  color: var(--term-brown-soft);
  margin-bottom: 0.6rem;
}
.toc-list { display: flex; flex-direction: column; gap: 0.1rem; list-style: none; padding: 0; margin: 0; }
.toc-item.lvl-3 { padding-left: 0.8rem; }
.toc-link {
  display: block;
  width: 100%;
  text-align: left;
  font-size: 0.76rem;
  line-height: 1.5;
  padding: 0.2rem 0.4rem;
  color: var(--term-brown-soft);
  background: transparent;
  border: none;
  border-left: 2px solid transparent;
  cursor: pointer;
  border-radius: 0 3px 3px 0;
  transition: all 0.16s ease;
}
.toc-link:hover { color: var(--term-gold); background: rgba(240, 180, 41, 0.08); }
.toc-item.active .toc-link {
  color: var(--term-red);
  border-left-color: var(--term-red);
  background: rgba(192, 57, 43, 0.06);
  font-weight: 700;
}

/* 上下篇 */
.neighbors {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1rem;
  margin-top: 3.5rem;
  padding-top: 2rem;
  border-top: 1px dashed var(--term-line);
}
.nb {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  padding: 1rem 1.1rem;
  text-decoration: none;
  background: var(--term-glass);
  border: 1px solid var(--term-line);
  border-radius: 6px;
  transition: all 0.18s ease;
}
.nb.next { text-align: right; }
.nb:hover { border-color: var(--term-gold); box-shadow: 0 6px 20px rgba(217, 144, 23, 0.16); }
.nb-label { font-size: 0.72rem; letter-spacing: 0.08em; color: var(--term-brown-soft); }
.nb:hover .nb-label { color: var(--term-gold); }
.nb-title { font-size: 0.95rem; font-weight: 600; color: var(--ui-text-highlighted); display: -webkit-box; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
@media (max-width: 640px) {
  .neighbors { grid-template-columns: 1fr; }
}
</style>
