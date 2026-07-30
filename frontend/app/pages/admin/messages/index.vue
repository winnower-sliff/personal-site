<script setup lang="ts">
definePageMeta({ layout: 'admin' })
const { restore } = useAuth()
restore()
const route = useRoute()
const router = useRouter()

const unread = computed(() => route.query.unread === '1')
const page = ref(Number(route.query.page) || 1)

const { data, pending, refresh } = await useAsyncData('admin-messages', () =>
  adminFetch<Paginated<Message>>('/admin/messages', { query: { page: page.value, size: 10, unread: unread.value ? '1' : undefined } }),
)

const list = computed(() => data.value?.data.list ?? [])
const total = computed(() => data.value?.data.total ?? 0)

watch(page, (p) => router.push({ query: { ...route.query, page: p > 1 ? p : undefined } }))

const setFilter = (u: boolean) => {
  page.value = 1
  router.push({ query: { ...route.query, unread: u ? '1' : undefined, page: undefined } })
}

const toggleRead = async (m: Message) => {
  try {
    await adminFetch(`/admin/messages/${m.id}`, { method: 'PUT', body: { isRead: !m.isRead } })
    refresh()
  } catch (e: any) {
    alert(e?.data?.message || '操作失败')
  }
}
const remove = async (m: Message) => {
  if (!confirm('确认删除该留言？')) return
  try {
    await adminFetch(`/admin/messages/${m.id}`, { method: 'DELETE' })
    refresh()
  } catch (e: any) {
    alert(e?.data?.message || '删除失败')
  }
}

useHead({ title: '留言管理 - 管理后台' })
</script>

<template>
  <div class="p-6">
    <h1 class="text-2xl font-bold text-highlighted">留言管理</h1>

    <div class="mt-4 flex gap-2">
      <UButton size="xs" :color="!unread ? 'primary' : 'neutral'" :variant="!unread ? 'soft' : 'ghost'" @click="setFilter(false)">全部</UButton>
      <UButton size="xs" :color="unread ? 'primary' : 'neutral'" :variant="unread ? 'soft' : 'ghost'" @click="setFilter(true)">未读</UButton>
    </div>

    <div v-if="pending" class="mt-6 text-muted">加载中...</div>
    <div v-else-if="!list.length" class="mt-6 text-center text-muted">暂无留言</div>
    <div v-else class="mt-6 space-y-3">
      <UCard v-for="m in list" :key="m.id" :class="!m.isRead ? 'ring-2 ring-primary/40' : ''">
        <div class="flex flex-wrap items-center gap-2 text-sm">
          <span class="font-medium text-highlighted">{{ m.name }}</span>
          <UBadge v-if="!m.isRead" color="primary" variant="subtle" size="sm">未读</UBadge>
          <span class="text-muted">{{ formatDate(m.createdAt) }}</span>
          <span class="text-muted">· {{ m.ip }}</span>
        </div>
        <p v-if="m.email" class="mt-1 text-xs text-muted">{{ m.email }}</p>
        <p class="mt-2 whitespace-pre-wrap text-sm">{{ m.content }}</p>
        <div class="mt-3 flex gap-2">
          <UButton size="xs" color="neutral" variant="ghost" :icon="m.isRead ? 'i-lucide-mail-open' : 'i-lucide-mail'" @click="toggleRead(m)">{{ m.isRead ? '标为未读' : '标为已读' }}</UButton>
          <UButton size="xs" color="error" variant="ghost" icon="i-lucide-trash-2" @click="remove(m)">删除</UButton>
        </div>
      </UCard>
    </div>

    <div v-if="total > 10" class="mt-8 flex justify-center">
      <UPagination v-model:page="page" :total="total" :items-per-page="10" />
    </div>
  </div>
</template>
