<script setup lang="ts">
definePageMeta({ layout: 'admin' })
const { restore } = useAuth()
restore()
const { data, refresh } = useAsyncData('admin-tags', () => adminFetch<{ list: Tag[] }>('/admin/tags'))
const list = computed(() => data.value?.data.list ?? [])

const editing = ref(false)
const editingId = ref<number | null>(null)
const form = reactive({ name: '', slug: '' })

const reset = () => { Object.assign(form, { name: '', slug: '' }); editingId.value = null }
const onNew = () => { reset(); editing.value = true }
const onEdit = (t: Tag) => { Object.assign(form, { name: t.name, slug: t.slug }); editingId.value = t.id; editing.value = true }
const onSubmit = async () => {
  if (!form.name) return
  if (editingId.value) await adminFetch(`/admin/tags/${editingId.value}`, { method: 'PUT', body: form })
  else await adminFetch('/admin/tags', { method: 'POST', body: form })
  editing.value = false; reset(); refresh()
}
const onDelete = async (id: number) => { if (confirm('删除该标签？')) { await adminFetch(`/admin/tags/${id}`, { method: 'DELETE' }); refresh() } }
useHead({ title: '标签管理 - 管理后台' })
</script>

<template>
  <div class="p-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-highlighted">标签管理</h1>
      <UButton icon="i-lucide-plus" @click="onNew">新建标签</UButton>
    </div>

    <UCard v-if="editing" class="mt-4">
      <div class="grid gap-4 md:grid-cols-2">
        <UFormField label="名称"><UInput v-model="form.name" class="w-full" /></UFormField>
        <UFormField label="slug（留空自动）"><UInput v-model="form.slug" class="w-full" /></UFormField>
      </div>
      <div class="mt-4 flex gap-2">
        <UButton @click="onSubmit">保存</UButton>
        <UButton color="neutral" variant="ghost" @click="editing = false">取消</UButton>
      </div>
    </UCard>

    <div class="mt-4 flex flex-wrap gap-2">
      <UCard v-for="t in list" :key="t.id" class="px-3 py-2">
        <div class="flex items-center gap-2 text-sm">
          <span>#{{ t.name }}</span>
          <UButton size="xs" color="neutral" variant="ghost" icon="i-lucide-pencil" @click="onEdit(t)" />
          <UButton size="xs" color="error" variant="ghost" icon="i-lucide-trash-2" @click="onDelete(t.id)" />
        </div>
      </UCard>
      <p v-if="!list.length" class="w-full py-8 text-center text-muted">暂无标签</p>
    </div>
  </div>
</template>
