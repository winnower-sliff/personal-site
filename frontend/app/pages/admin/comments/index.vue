<script setup lang="ts">
definePageMeta({ layout: 'admin' })
const { restore } = useAuth()
restore()
const route = useRoute()
const router = useRouter()

const status = computed(() => (route.query.status as string) || '')
const page = ref(Number(route.query.page) || 1)

const { data, pending, refresh } = await useAsyncData('admin-comments', () =>
  adminFetch<Paginated<Comment>>('/admin/comments', { query: { page: page.value, size: 10, status: status.value || undefined } }),
)

const list = computed(() => data.value?.data.list ?? [])
const total = computed(() => data.value?.data.total ?? 0)

watch(page, (p) => router.push({ query: { ...route.query, page: p > 1 ? p : undefined } }))

const setStatus = (s: string) => {
  page.value = 1
  router.push({ query: { ...route.query, status: s || undefined, page: undefined } })
}

const review = async (c: Comment, s: string) => {
  try {
    await adminFetch(`/admin/comments/${c.id}`, { method: 'PUT', body: { status: s } })
    refresh()
  } catch (e: any) {
    alert(e?.data?.message || '操作失败')
  }
}
const remove = async (c: Comment) => {
  if (!confirm('确认删除该评论？')) return
  try {
    await adminFetch(`/admin/comments/${c.id}`, { method: 'DELETE' })
    refresh()
  } catch (e: any) {
    alert(e?.data?.message || '删除失败')
  }
}

const statusBadge = (s: string) => (s === 'approved' ? 'success' : s === 'rejected' ? 'error' : 'warning')
const statusText = (s: string) => (s === 'approved' ? '已通过' : s === 'rejected' ? '已拒绝' : '待审核')

useHead({ title: '评论管理 - 管理后台' })
</script>

<template>
  <div class="p-6">
    <h1 class="text-2xl font-bold text-highlighted">评论管理</h1>

    <div class="mt-4 flex flex-wrap gap-2">
      <UButton size="xs" :color="!status ? 'primary' : 'neutral'" :variant="!status ? 'soft' : 'ghost'" @click="setStatus('')">全部</UButton>
      <UButton size="xs" :color="status === 'pending' ? 'primary' : 'neutral'" :variant="status === 'pending' ? 'soft' : 'ghost'" @click="setStatus('pending')">待审核</UButton>
      <UButton size="xs" :color="status === 'approved' ? 'primary' : 'neutral'" :variant="status === 'approved' ? 'soft' : 'ghost'" @click="setStatus('approved')">已通过</UButton>
      <UButton size="xs" :color="status === 'rejected' ? 'primary' : 'neutral'" :variant="status === 'rejected' ? 'soft' : 'ghost'" @click="setStatus('rejected')">已拒绝</UButton>
    </div>

    <div v-if="pending" class="mt-6 text-muted">加载中...</div>
    <div v-else-if="!list.length" class="mt-6 text-center text-muted">暂无评论</div>
    <div v-else class="mt-6 space-y-3">
      <UCard v-for="c in list" :key="c.id">
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2 text-sm">
              <span class="font-medium text-highlighted">{{ c.nickname }}</span>
              <UBadge :color="statusBadge(c.status)" variant="subtle" size="sm">{{ statusText(c.status) }}</UBadge>
              <span class="text-muted">{{ formatDate(c.createdAt) }}</span>
              <span class="text-muted">· {{ c.ip }}</span>
            </div>
            <p class="mt-2 whitespace-pre-wrap text-sm">{{ c.content }}</p>
          </div>
        </div>
        <div class="mt-3 flex gap-2">
          <UButton v-if="c.status !== 'approved'" size="xs" color="success" variant="soft" icon="i-lucide-check" @click="review(c, 'approved')">通过</UButton>
          <UButton v-if="c.status !== 'rejected'" size="xs" color="warning" variant="soft" icon="i-lucide-x" @click="review(c, 'rejected')">拒绝</UButton>
          <UButton size="xs" color="error" variant="ghost" icon="i-lucide-trash-2" @click="remove(c)">删除</UButton>
        </div>
      </UCard>
    </div>

    <div v-if="total > 10" class="mt-8 flex justify-center">
      <UPagination v-model:page="page" :total="total" :items-per-page="10" />
    </div>
  </div>
</template>
