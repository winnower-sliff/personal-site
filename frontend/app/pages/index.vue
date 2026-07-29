<script setup lang="ts">
const base = useApiBase()
const { data: configData } = await useFetch<ApiResponse<SiteConfigMap>>('/config', { baseURL: base })
const { data: postsData } = await useFetch<ApiResponse<Paginated<Post>>>('/posts', { baseURL: base, query: { size: 3 } })
const { data: projectsData } = await useFetch<ApiResponse<{ list: Project[] }>>('/projects', { baseURL: base })
const { data: linksData } = await useFetch<ApiResponse<{ list: Link[] }>>('/links', { baseURL: base })

const config = computed(() => configData.value?.data ?? {})
const posts = computed(() => postsData.value?.data.list ?? [])
const projects = computed(() => projectsData.value?.data.list ?? [])
const links = computed(() => linksData.value?.data.list ?? [])

useHead({ title: () => config.value['site_author'] || 'Personal Site' })
</script>

<template>
  <div>
    <section class="border-b border-default bg-elevated/40">
      <UContainer class="py-24 text-center">
        <h1 class="text-4xl font-extrabold tracking-tight text-highlighted sm:text-6xl">
          {{ config['hero_title'] || '你好，欢迎来到我的个人网站' }}
        </h1>
        <p class="mx-auto mt-6 max-w-2xl text-lg text-muted">
          {{ config['hero_subtitle'] || '在这里分享我的技术与生活' }}
        </p>
        <div class="mt-8 flex justify-center gap-3">
          <UButton to="/blog" icon="i-lucide-book-open" size="lg">阅读博客</UButton>
          <UButton to="/projects" color="neutral" variant="outline" size="lg">查看项目</UButton>
        </div>
      </UContainer>
    </section>

    <UContainer class="py-16">
      <div class="mb-8 flex items-center justify-between">
        <h2 class="text-2xl font-bold text-highlighted">最新文章</h2>
        <ULink to="/blog" class="text-sm text-primary">查看全部 →</ULink>
      </div>
      <div v-if="posts.length" class="grid gap-6 md:grid-cols-3">
        <NuxtLink v-for="p in posts" :key="p.id" :to="`/blog/${p.slug}`">
          <UCard class="h-full transition hover:ring-2 hover:ring-primary">
            <h3 class="text-lg font-semibold text-highlighted line-clamp-2">{{ p.title }}</h3>
            <p class="mt-2 text-sm text-muted line-clamp-3">{{ p.summary }}</p>
            <div class="mt-4 flex items-center gap-2 text-xs text-muted">
              <span v-if="p.category" class="text-primary">{{ p.category.name }}</span>
              <span>·</span>
              <span>{{ formatDate(p.publishedAt) }}</span>
            </div>
          </UCard>
        </NuxtLink>
      </div>
      <p v-else class="py-12 text-center text-muted">还没有文章</p>
    </UContainer>

    <UContainer class="py-16">
      <div class="mb-8 flex items-center justify-between">
        <h2 class="text-2xl font-bold text-highlighted">项目</h2>
        <ULink to="/projects" class="text-sm text-primary">查看全部 →</ULink>
      </div>
      <div v-if="projects.length" class="grid gap-6 md:grid-cols-2">
        <UCard v-for="pr in projects" :key="pr.id">
          <h3 class="text-lg font-semibold text-highlighted">{{ pr.name }}</h3>
          <p class="mt-2 text-sm text-muted line-clamp-2">{{ pr.description }}</p>
          <div v-if="pr.techStack" class="mt-3 flex flex-wrap gap-1">
            <UBadge v-for="(t, i) in pr.techStack.split(',')" :key="i" color="neutral" variant="subtle" size="sm">{{ t.trim() }}</UBadge>
          </div>
          <div class="mt-4 flex gap-3 text-sm">
            <ULink v-if="pr.demoUrl" :to="pr.demoUrl" target="_blank" class="text-primary">演示 →</ULink>
            <ULink v-if="pr.repoUrl" :to="pr.repoUrl" target="_blank" class="text-muted">源码 →</ULink>
          </div>
        </UCard>
      </div>
    </UContainer>

    <UContainer v-if="links.length" class="py-16">
      <h2 class="mb-8 text-2xl font-bold text-highlighted">友情链接</h2>
      <div class="grid gap-4 sm:grid-cols-2 md:grid-cols-3">
        <UButton
          v-for="l in links"
          :key="l.id"
          :to="l.url"
          target="_blank"
          color="neutral"
          variant="outline"
          class="justify-start"
        >
          <div class="text-left">
            <div class="font-medium">{{ l.name }}</div>
            <div v-if="l.description" class="text-xs text-muted">{{ l.description }}</div>
          </div>
        </UButton>
      </div>
    </UContainer>
  </div>
</template>
