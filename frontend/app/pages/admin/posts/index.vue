<script setup lang="ts">
definePageMeta({ layout: 'admin' })
const { restore } = useAuth()
restore()

const page = ref(1)
const keyword = ref('')
const status = ref('')

const { data, pending, refresh } = useAsyncData(
  'admin-posts',
  () => adminFetch<Paginated<Post>>('/admin/posts', {
    query: { page: page.value, size: 10, keyword: keyword.value, status: status.value },
  }),
  { watch: [page] },
)
const posts = computed(() => data.value?.data.list ?? [])
const total = computed(() => data.value?.data.total ?? 0)

const onSearch = () => { page.value = 1; refresh() }
const onDelete = async (id: number) => {
  if (!confirm('确认删除该文章？相关评论将一并删除。')) return
  await adminFetch(`/admin/posts/${id}`, { method: 'DELETE' })
  if (expandedId.value === id) { expandedId.value = null; comments.value = [] }
  refresh()
}
const statusText = (s: string) => (s === 'published' ? '已发布' : '草稿')

// Inline comments management: expanding a post row lazily loads its comments.
const expandedId = ref<number | null>(null)
const comments = ref<Comment[]>([])
const commentsLoading = ref(false)

const toggleComments = async (p: Post) => {
  if (expandedId.value === p.id) {
    expandedId.value = null
    comments.value = []
    return
  }
  expandedId.value = p.id
  commentsLoading.value = true
  try {
    const res = await adminFetch<{ list: Comment[] }>(`/admin/posts/${p.id}/comments`)
    comments.value = res.data.list ?? []
  } catch {
    comments.value = []
  } finally {
    commentsLoading.value = false
  }
}

const onDelComment = async (commentId: number) => {
  if (!confirm('确认删除该评论？')) return
  await adminFetch(`/admin/comments/${commentId}`, { method: 'DELETE' })
  comments.value = comments.value.filter((c) => c.id !== commentId)
}

useHead({ title: '文章管理 - 管理后台' })
</script>

<template>
  <div class="p-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-highlighted">文章管理</h1>
      <UButton to="/admin/posts/edit?mode=create" icon="i-lucide-plus">新建文章</UButton>
    </div>

    <div class="mt-4 flex flex-wrap gap-3">
      <UInput v-model="keyword" placeholder="搜索标题" class="w-64" @keyup.enter="onSearch" />
      <USelectMenu
        v-model="status"
        :items="[{ label: '全部', value: '' }, { label: '已发布', value: 'published' }, { label: '草稿', value: 'draft' }]"
        value-key="value"
        class="w-32"
        @update:model-value="onSearch"
      />
      <UButton color="neutral" variant="outline" @click="onSearch">搜索</UButton>
    </div>

    <UCard class="mt-4">
      <div v-if="pending" class="py-8 text-center text-muted">加载中...</div>
      <table v-else class="w-full text-sm">
        <thead class="text-muted">
          <tr class="border-b border-default">
            <th class="py-2 text-left">标题</th>
            <th class="py-2 text-left">分类</th>
            <th class="py-2 text-left">状态</th>
            <th class="py-2 text-left">阅读</th>
            <th class="py-2 text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <template v-for="p in posts" :key="p.id">
            <tr class="border-b border-default">
              <td class="py-2">{{ p.title }}</td>
              <td class="py-2 text-muted">{{ p.category?.name || '-' }}</td>
              <td class="py-2">
                <UBadge :color="p.status === 'published' ? 'success' : 'neutral'" variant="subtle" size="sm">{{ statusText(p.status) }}</UBadge>
              </td>
              <td class="py-2 text-muted">{{ p.views }}</td>
              <td class="py-2 text-right whitespace-nowrap">
                <UButton :to="`/admin/posts/edit?id=${p.id}`" size="xs" color="neutral" variant="ghost">编辑</UButton>
                <UButton
                  size="xs"
                  :color="expandedId === p.id ? 'primary' : 'neutral'"
                  variant="ghost"
                  :icon="expandedId === p.id ? 'i-lucide-chevron-up' : 'i-lucide-message-square'"
                  @click="toggleComments(p)"
                >评论</UButton>
                <UButton size="xs" color="error" variant="ghost" @click="onDelete(p.id)">删除</UButton>
              </td>
            </tr>
            <tr v-if="expandedId === p.id">
              <td colspan="5" class="bg-elevated/40 p-4">
                <div v-if="commentsLoading" class="py-4 text-center text-muted">加载中...</div>
                <div v-else-if="!comments.length" class="py-4 text-center text-muted">该文章暂无评论</div>
                <div v-else class="space-y-3">
                  <div v-for="c in comments" :key="c.id" class="rounded border border-default p-3">
                    <div class="flex items-center justify-between">
                      <div class="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
                        <span class="font-medium text-highlighted">{{ c.nickname }}</span>
                        <span class="text-muted">{{ formatDate(c.createdAt) }}</span>
                        <span class="text-muted">IP: {{ c.ip }}</span>
                      </div>
                      <UButton size="xs" color="error" variant="ghost" icon="i-lucide-trash-2" @click="onDelComment(c.id)">删除</UButton>
                    </div>
                    <p class="mt-2 whitespace-pre-wrap text-sm">{{ c.content }}</p>
                  </div>
                </div>
              </td>
            </tr>
          </template>
          <tr v-if="!posts.length"><td colspan="5" class="py-8 text-center text-muted">暂无文章</td></tr>
        </tbody>
      </table>
    </UCard>

    <div v-if="total > 10" class="mt-6 flex justify-center">
      <UPagination v-model:page="page" :total="total" :items-per-page="10" />
    </div>
  </div>
</template>
