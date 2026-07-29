<script setup lang="ts">
definePageMeta({ layout: 'admin' })
const { restore } = useAuth()
restore()
const { data, refresh } = useAsyncData('admin-projects', () => adminFetch<{ list: Project[] }>('/admin/projects'))
const list = computed(() => data.value?.data.list ?? [])

const editing = ref(false)
const editingId = ref<number | null>(null)
const form = reactive({ name: '', description: '', cover: '', techStack: '', demoUrl: '', repoUrl: '', sort: 0 })

const reset = () => { Object.assign(form, { name: '', description: '', cover: '', techStack: '', demoUrl: '', repoUrl: '', sort: 0 }); editingId.value = null }
const onNew = () => { reset(); editing.value = true }
const onEdit = (p: Project) => {
  Object.assign(form, { name: p.name, description: p.description, cover: p.cover, techStack: p.techStack, demoUrl: p.demoUrl, repoUrl: p.repoUrl, sort: p.sort })
  editingId.value = p.id; editing.value = true
}
const onSubmit = async () => {
  if (!form.name) return
  if (editingId.value) await adminFetch(`/admin/projects/${editingId.value}`, { method: 'PUT', body: form })
  else await adminFetch('/admin/projects', { method: 'POST', body: form })
  editing.value = false; reset(); refresh()
}
const onDelete = async (id: number) => { if (confirm('删除该项目？')) { await adminFetch(`/admin/projects/${id}`, { method: 'DELETE' }); refresh() } }
useHead({ title: '项目管理 - 管理后台' })
</script>

<template>
  <div class="p-6">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-highlighted">项目管理</h1>
      <UButton icon="i-lucide-plus" @click="onNew">新建项目</UButton>
    </div>

    <UCard v-if="editing" class="mt-4">
      <div class="grid gap-4 md:grid-cols-2">
        <UFormField label="名称"><UInput v-model="form.name" class="w-full" /></UFormField>
        <UFormField label="封面 URL"><UInput v-model="form.cover" class="w-full" /></UFormField>
        <UFormField label="演示地址"><UInput v-model="form.demoUrl" class="w-full" /></UFormField>
        <UFormField label="源码地址"><UInput v-model="form.repoUrl" class="w-full" /></UFormField>
        <UFormField label="技术栈（逗号分隔）"><UInput v-model="form.techStack" class="w-full" /></UFormField>
        <UFormField label="排序"><UInput v-model.number="form.sort" type="number" class="w-full" /></UFormField>
        <UFormField label="描述" class="md:col-span-2"><UTextarea v-model="form.description" :rows="3" class="w-full" /></UFormField>
      </div>
      <div class="mt-4 flex gap-2">
        <UButton @click="onSubmit">保存</UButton>
        <UButton color="neutral" variant="ghost" @click="editing = false">取消</UButton>
      </div>
    </UCard>

    <div class="mt-4 grid gap-4 md:grid-cols-2">
      <UCard v-for="p in list" :key="p.id">
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <h3 class="font-semibold text-highlighted">{{ p.name }}</h3>
            <p class="mt-1 line-clamp-2 text-sm text-muted">{{ p.description }}</p>
            <div v-if="p.techStack" class="mt-2 flex flex-wrap gap-1">
              <UBadge v-for="(t, i) in p.techStack.split(',')" :key="i" color="neutral" variant="subtle" size="sm">{{ t.trim() }}</UBadge>
            </div>
          </div>
          <div class="flex shrink-0 gap-1">
            <UButton size="xs" color="neutral" variant="ghost" @click="onEdit(p)">编辑</UButton>
            <UButton size="xs" color="error" variant="ghost" @click="onDelete(p.id)">删除</UButton>
          </div>
        </div>
      </UCard>
      <p v-if="!list.length" class="col-span-2 py-8 text-center text-muted">暂无项目</p>
    </div>
  </div>
</template>
