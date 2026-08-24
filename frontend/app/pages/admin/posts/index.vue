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
  refresh()
}
const statusText = (s: string) => (s === 'published' ? '已发布' : '草稿')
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
          <tr v-for="p in posts" :key="p.id" class="border-b border-default">
            <td class="py-2">
              <NuxtLink :to="`/blog/${p.id}`" target="_blank" class="font-medium hover:text-primary">{{ p.title }}</NuxtLink>
            </td>
            <td class="py-2 text-muted">{{ p.category?.name || '-' }}</td>
            <td class="py-2">
              <UBadge :color="p.status === 'published' ? 'success' : 'neutral'" variant="subtle" size="sm">{{ statusText(p.status) }}</UBadge>
            </td>
            <td class="py-2 text-muted">{{ p.views }}</td>
            <td class="py-2 text-right whitespace-nowrap">
              <UButton :to="`/admin/posts/edit?id=${p.id}`" size="xs" color="neutral" variant="ghost" icon="i-lucide-pencil">编辑</UButton>
              <UButton
                :to="`/admin/posts/${p.id}/comments`"
                size="xs"
                color="neutral"
                variant="ghost"
                icon="i-lucide-message-square"
              >评论 ({{ p.commentCount ?? 0 }})</UButton>
              <UButton size="xs" color="error" variant="ghost" icon="i-lucide-trash-2" @click="onDelete(p.id)">删除</UButton>
            </td>
          </tr>
          <tr v-if="!posts.length"><td colspan="5" class="py-8 text-center text-muted">暂无文章</td></tr>
        </tbody>
      </table>
    </UCard>

    <div v-if="total > 10" class="mt-6 flex justify-center">
      <UPagination v-model:page="page" :total="total" :items-per-page="10" />
    </div>
  </div>
</template>
