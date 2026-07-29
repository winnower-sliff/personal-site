<script setup lang="ts">
definePageMeta({ layout: 'admin' })
const { restore } = useAuth()
restore()
const { data, refresh } = useAsyncData('admin-categories', () => adminFetch<{ list: Category[] }>('/admin/categories'))
const list = computed(() => data.value?.data.list ?? [])

const editing = ref(false)
const editingId = ref<number | null>(null)
const form = reactive({ name: '', slug: '', description: '', sort: 0 })

const reset = () => { Object.assign(form, { name: '', slug: '', description: '', sort: 0 }); editingId.value = null }
const onNew = () => { reset(); editing.value = true }
const onEdit = (c: Category) => { Object.assign(form, { name: c.name, slug: c.slug, description: c.description, sort: c.sort }); editingId.value = c.id; editing.value = true }
const onSubmit = async () => {
  if (!form.name) return
  if (editingId.value) await adminFetch(`/admin/categories/${editingId.value}`, { method: 'PUT', body: form })
  else await adminFetch('/admin/categories', { method: 'POST', body: form })
  editing.value = false; reset(); refresh()
}
const onDelete = async (id: number) => { if (confirm('删除该分类？')) { await adminFetch(`/admin/categories/${id}`, { method: 'DELETE' }); refresh() } }
useHead({ title: '分类管理 - 管理后台' })
</script>

<template>
  <div class="p-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-highlighted">分类管理</h1>
      <UButton icon="i-lucide-plus" @click="onNew">新建分类</UButton>
    </div>

    <UCard v-if="editing" class="mt-4">
      <div class="grid gap-4 md:grid-cols-2">
        <UFormField label="名称"><UInput v-model="form.name" class="w-full" /></UFormField>
        <UFormField label="slug（留空自动）"><UInput v-model="form.slug" class="w-full" /></UFormField>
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
            <th class="py-2 text-left">slug</th>
            <th class="py-2 text-left">描述</th>
            <th class="py-2 text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in list" :key="c.id" class="border-b border-default">
            <td class="py-2">{{ c.name }}</td>
            <td class="py-2 text-muted">{{ c.slug }}</td>
            <td class="py-2 text-muted">{{ c.description }}</td>
            <td class="py-2 text-right whitespace-nowrap">
              <UButton size="xs" color="neutral" variant="ghost" @click="onEdit(c)">编辑</UButton>
              <UButton size="xs" color="error" variant="ghost" @click="onDelete(c.id)">删除</UButton>
            </td>
          </tr>
          <tr v-if="!list.length"><td colspan="4" class="py-8 text-center text-muted">暂无分类</td></tr>
        </tbody>
      </table>
    </UCard>
  </div>
</template>
