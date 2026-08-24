<script setup lang="ts">
definePageMeta({ layout: 'admin' })
const { restore } = useAuth()
restore()

const route = useRoute()
const id = computed(() => Number(route.params.id))
const page = ref(1)

const { data: postData } = await useAsyncData(
  'admin-post-title',
  () => adminFetch<Post>(`/admin/posts/${id.value}`),
  { watch: [id] },
)
const postTitle = computed(() => postData.value?.data.title ?? `#${id.value}`)

const { data, pending, refresh } = useAsyncData(
  'admin-post-comments',
  () => adminFetch<Paginated<Comment>>(`/admin/posts/${id.value}/comments`, {
    query: { page: page.value, size: 20 },
  }),
  { watch: [page, id] },
)
const comments = computed(() => data.value?.data.list ?? [])
const total = computed(() => data.value?.data.total ?? 0)

const onDelete = async (commentId: number) => {
  if (!confirm('确认删除该评论？')) return
  await adminFetch(`/admin/comments/${commentId}`, { method: 'DELETE' })
  if (comments.value.length === 1 && page.value > 1) {
    page.value--
  } else {
    await refresh()
  }
}

useHead({ title: '评论管理 - 管理后台' })
</script>

<template>
  <div class="p-6">
    <div class="flex items-center gap-3">
      <UButton to="/admin/posts" icon="i-lucide-arrow-left" color="neutral" variant="ghost" size="sm">返回</UButton>
      <h1 class="text-2xl font-bold text-highlighted">《{{ postTitle }}》的评论</h1>
    </div>

    <UCard class="mt-4">
      <div v-if="pending" class="py-8 text-center text-muted">加载中...</div>
      <div v-else-if="!comments.length" class="py-8 text-center text-muted">该文章暂无评论</div>
      <div v-else class="space-y-3">
        <div v-for="c in comments" :key="c.id" class="rounded border border-default p-3">
          <div class="flex items-center justify-between">
            <div class="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
              <span class="font-medium text-highlighted">{{ c.nickname }}</span>
              <span class="text-muted">{{ formatDate(c.createdAt) }}</span>
              <span class="text-muted">IP: {{ c.ip }}</span>
            </div>
            <UButton size="xs" color="error" variant="ghost" icon="i-lucide-trash-2" @click="onDelete(c.id)">删除</UButton>
          </div>
          <p class="mt-2 whitespace-pre-wrap text-sm">{{ c.content }}</p>
        </div>
      </div>
    </UCard>

    <div v-if="total > 20" class="mt-6 flex justify-center">
      <UPagination v-model:page="page" :total="total" :items-per-page="20" />
    </div>
  </div>
</template>
