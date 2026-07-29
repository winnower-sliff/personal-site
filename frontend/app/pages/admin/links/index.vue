<script setup lang="ts">
definePageMeta({ layout: 'admin' })
const { restore } = useAuth()
restore()
const { data, refresh } = useAsyncData('admin-links', () => adminFetch<{ list: Link[] }>('/admin/links'))
const list = computed(() => data.value?.data.list ?? [])

const editing = ref(false)
const editingId = ref<number | null>(null)
const form = reactive({ name: '', url: '', description: '', logo: '', sort: 0, status: 1 })

const reset = () => { Object.assign(form, { name: '', url: '', description: '', logo: '', sort: 0, status: 1 }); editingId.value = null }
const onNew = () => { reset(); editing.value = true }
const onEdit = (l: Link) => {
  Object.assign(form, { name: l.name, url: l.url, description: l.description, logo: l.logo, sort: l.sort, status: l.status })
  editingId.value = l.id; editing.value = true
}
const onSubmit = async () => {
  if (!form.name || !form.url) return
  if (editingId.value) await adminFetch(`/admin/links/${editingId.value}`, { method: 'PUT', body: form })
  else await adminFetch('/admin/links', { method: 'POST', body: form })
  editing.value = false; reset(); refresh()
}
const onDelete = async (id: number) => { if (confirm('删除该友链？')) { await adminFetch(`/admin/links/${id}`, { method: 'DELETE' }); refresh() } }
useHead({ title: '友链管理 - 管理后台' })
</script>

<template>
  <div class="p-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-highlighted">友链管理</h1>
      <UButton icon="i-lucide-plus" @click="onNew">新建友链</UButton>
    </div>

    <UCard v-if="editing" class="mt-4">
      <div class="grid gap-4 md:grid-cols-2">
        <UFormField label="名称"><UInput v-model="form.name" class="w-full" /></UFormField>
        <UFormField label="URL"><UInput v-model="form.url" class="w-full" /></UFormField>
        <UFormField label="Logo URL"><UInput v-model="form.logo" class="w-full" /></UFormField>
        <UFormField label="排序"><UInput v-model.number="form.sort" type="number" class="w-full" /></UFormField>
        <UFormField label="描述" class="md:col-span-2"><UInput v-model="form.description" class="w-full" /></UFormField>
      </div>
      <div class="mt-4 flex gap-2">
        <UButton @click="onSubmit">保存</UButton>
        <UButton color="neutral" variant="ghost" @click="editing = false">取消</UButton>
      </div>
    </UCard>

    <UCard class="mt-4">
      <table class="w-full text-sm">
        <thead class="text-muted">
          <tr class="border-b border-default">
            <th class="py-2 text-left">名称</th>
            <th class="py-2 text-left">URL</th>
            <th class="py-2 text-left">状态</th>
            <th class="py-2 text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="l in list" :key="l.id" class="border-b border-default">
            <td class="py-2">{{ l.name }}</td>
            <td class="max-w-[200px] truncate py-2 text-muted">{{ l.url }}</td>
            <td class="py-2"><UBadge :color="l.status === 1 ? 'success' : 'neutral'" variant="subtle" size="sm">{{ l.status === 1 ? '显示' : '隐藏' }}</UBadge></td>
            <td class="py-2 text-right whitespace-nowrap">
              <UButton size="xs" color="neutral" variant="ghost" @click="onEdit(l)">编辑</UButton>
              <UButton size="xs" color="error" variant="ghost" @click="onDelete(l.id)">删除</UButton>
            </td>
          </tr>
          <tr v-if="!list.length"><td colspan="4" class="py-8 text-center text-muted">暂无友链</td></tr>
        </tbody>
      </table>
    </UCard>
  </div>
</template>
