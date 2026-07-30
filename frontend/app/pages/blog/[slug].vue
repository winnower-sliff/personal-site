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

useHead({
  title: () => `${post.value.title} - 博客`,
  meta: [{ name: 'description', content: () => post.value.summary }],
})
</script>

<template>
  <UContainer class="max-w-3xl py-12">
    <ULink to="/blog" class="text-sm text-muted hover:text-primary">← 返回列表</ULink>

    <article class="mt-6">
      <h1 class="text-4xl font-extrabold tracking-tight text-highlighted">{{ post.title }}</h1>
      <div class="mt-4 flex flex-wrap items-center gap-2 text-sm text-muted">
        <UBadge v-if="post.category" color="primary" variant="subtle">{{ post.category.name }}</UBadge>
        <UBadge v-for="t in post.tags" :key="t.id" color="neutral" variant="subtle">#{{ t.name }}</UBadge>
        <span>{{ formatDate(post.publishedAt) }}</span>
        <span>· {{ post.views }} 阅读</span>
      </div>

      <div class="prose prose-primary dark:prose-invert mt-8 max-w-none" v-html="html" />
    </article>

    <Comments target-type="post" :target-id="post.id" />
  </UContainer>
</template>
