<script setup lang="ts">
definePageMeta({ layout: 'admin' })
const { restore } = useAuth()
restore()

interface Stats {
  posts: number
  publishedPosts: number
  projects: number
  links: number
  messages: number
  comments: number
  visits: number
  recentPosts: Post[]
  recentMessages: { id: number; name: string; content: string }[]
}

const { data, pending } = useAsyncData('admin-stats', () => adminFetch<Stats>('/admin/stats'))
const s = computed(() => data.value?.data)

const cards = computed(() => [
  { label: '文章', value: s.value?.posts ?? 0, icon: 'i-lucide-file-text', sub: `已发布 ${s.value?.publishedPosts ?? 0}` },
  { label: '项目', value: s.value?.projects ?? 0, icon: 'i-lucide-folder', sub: '' },
  { label: '友链', value: s.value?.links ?? 0, icon: 'i-lucide-link', sub: '' },
  { label: '留言', value: s.value?.messages ?? 0, icon: 'i-lucide-mail', sub: '' },
  { label: '评论', value: s.value?.comments ?? 0, icon: 'i-lucide-message-square', sub: '' },
  { label: '访问量', value: s.value?.visits ?? 0, icon: 'i-lucide-eye', sub: '' },
])
useHead({ title: '仪表盘 - 管理后台' })
</script>

<template>
  <div class="p-6">
    <h1 class="text-2xl font-bold text-highlighted">仪表盘</h1>

    <div v-if="pending" class="mt-6 text-muted">加载中...</div>
    <template v-else>
      <div class="mt-6 grid grid-cols-2 gap-4 md:grid-cols-3 lg:grid-cols-6">
        <UCard v-for="c in cards" :key="c.label">
          <div class="flex items-center gap-3">
            <UIcon :name="c.icon" class="size-8 shrink-0 text-primary" />
            <div class="min-w-0">
              <div class="text-2xl font-bold text-highlighted">{{ c.value }}</div>
              <div class="truncate text-xs text-muted">{{ c.label }}</div>
              <div v-if="c.sub" class="truncate text-xs text-muted">{{ c.sub }}</div>
            </div>
          </div>
        </UCard>
      </div>

      <div class="mt-8 grid gap-6 lg:grid-cols-2">
        <UCard>
          <template #header><h3 class="font-semibold text-highlighted">最近文章</h3></template>
          <div v-if="s?.recentPosts?.length" class="space-y-2">
            <NuxtLink
              v-for="p in s.recentPosts"
              :key="p.id"
              to="/admin/posts"
              class="flex items-center justify-between gap-2 text-sm hover:text-primary"
            >
              <span class="truncate">{{ p.title }}</span>
              <UBadge :color="p.status === 'published' ? 'success' : 'neutral'" variant="subtle" size="sm">
                {{ p.status === 'published' ? '已发布' : '草稿' }}
              </UBadge>
            </NuxtLink>
          </div>
          <p v-else class="text-sm text-muted">暂无文章</p>
        </UCard>
        <UCard>
          <template #header><h3 class="font-semibold text-highlighted">最近留言</h3></template>
          <div v-if="s?.recentMessages?.length" class="space-y-2">
            <div v-for="m in s.recentMessages" :key="m.id" class="text-sm">
              <span class="font-medium">{{ m.name }}</span>
              <span class="text-muted">: {{ m.content }}</span>
            </div>
          </div>
          <p v-else class="text-sm text-muted">暂无留言</p>
        </UCard>
      </div>
    </template>
  </div>
</template>
