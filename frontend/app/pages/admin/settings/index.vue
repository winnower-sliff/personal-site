<script setup lang="ts">
definePageMeta({ layout: 'admin' })
const { restore } = useAuth()
restore()

const tab = ref<'categories' | 'tags'>('categories')

// ===== 分类 =====
const { data: catData, refresh: catRefresh } = useAsyncData('admin-categories', () => adminFetch<{ list: Category[] }>('/admin/categories'))
const catList = computed(() => catData.value?.data.list ?? [])
const catEditing = ref(false)
const catEditingId = ref<number | null>(null)
const catForm = reactive({ name: '', slug: '', description: '', sort: 0 })
const catReset = () => { Object.assign(catForm, { name: '', slug: '', description: '', sort: 0 }); catEditingId.value = null }
const catNew = () => { catReset(); catEditing.value = true }
const catEdit = (c: Category) => { Object.assign(catForm, { name: c.name, slug: c.slug, description: c.description, sort: c.sort }); catEditingId.value = c.id; catEditing.value = true }
const catSubmit = async () => {
  if (!catForm.name) return
  if (catEditingId.value) await adminFetch(`/admin/categories/${catEditingId.value}`, { method: 'PUT', body: catForm })
  else await adminFetch('/admin/categories', { method: 'POST', body: catForm })
  catEditing.value = false; catReset(); catRefresh()
}
const catDelete = async (id: number) => { if (confirm('删除该分类？')) { await adminFetch(`/admin/categories/${id}`, { method: 'DELETE' }); catRefresh() } }

// ===== 标签 =====
const { data: tagData, refresh: tagRefresh } = useAsyncData('admin-tags', () => adminFetch<{ list: Tag[] }>('/admin/tags'))
const tagList = computed(() => tagData.value?.data.list ?? [])
const tagEditing = ref(false)
const tagEditingId = ref<number | null>(null)
const tagForm = reactive({ name: '', slug: '' })
const tagReset = () => { Object.assign(tagForm, { name: '', slug: '' }); tagEditingId.value = null }
const tagNew = () => { tagReset(); tagEditing.value = true }
const tagEdit = (t: Tag) => { Object.assign(tagForm, { name: t.name, slug: t.slug }); tagEditingId.value = t.id; tagEditing.value = true }
const tagSubmit = async () => {
  if (!tagForm.name) return
  if (tagEditingId.value) await adminFetch(`/admin/tags/${tagEditingId.value}`, { method: 'PUT', body: tagForm })
  else await adminFetch('/admin/tags', { method: 'POST', body: tagForm })
  tagEditing.value = false; tagReset(); tagRefresh()
}
const tagDelete = async (id: number) => { if (confirm('删除该标签？')) { await adminFetch(`/admin/tags/${id}`, { method: 'DELETE' }); tagRefresh() } }

useHead({ title: '设置 - 管理后台' })
</script>

<template>
  <div class="p-6">
    <h1 class="text-2xl font-bold text-highlighted">设置</h1>

    <div class="mt-4 flex gap-1 border-b border-default">
      <UButton :variant="tab === 'categories' ? 'soft' : 'ghost'" color="neutral" icon="i-lucide-folder-tree" @click="tab = 'categories'">分类</UButton>
      <UButton :variant="tab === 'tags' ? 'soft' : 'ghost'" color="neutral" icon="i-lucide-tag" @click="tab = 'tags'">标签</UButton>
    </div>

    <!-- 分类管理 -->
    <div v-show="tab === 'categories'" class="mt-4">
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-semibold text-highlighted">分类管理</h2>
        <UButton icon="i-lucide-plus" @click="catNew">新建分类</UButton>
      </div>

      <UCard v-if="catEditing" class="mt-4">
        <div class="grid gap-4 md:grid-cols-2">
          <UFormField label="名称"><UInput v-model="catForm.name" class="w-full" /></UFormField>
          <UFormField label="slug（留空自动）"><UInput v-model="catForm.slug" class="w-full" /></UFormField>
          <UFormField label="排序"><UInput v-model.number="catForm.sort" type="number" class="w-full" /></UFormField>
          <UFormField label="描述" class="md:col-span-2"><UInput v-model="catForm.description" class="w-full" /></UFormField>
        </div>
        <div class="mt-4 flex gap-2">
          <UButton @click="catSubmit">保存</UButton>
          <UButton color="neutral" variant="ghost" @click="catEditing = false">取消</UButton>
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
            <tr v-for="c in catList" :key="c.id" class="border-b border-default">
              <td class="py-2">{{ c.name }}</td>
              <td class="py-2 text-muted">{{ c.slug }}</td>
              <td class="py-2 text-muted">{{ c.description }}</td>
              <td class="py-2 text-right whitespace-nowrap">
                <UButton size="xs" color="neutral" variant="ghost" @click="catEdit(c)">编辑</UButton>
                <UButton size="xs" color="error" variant="ghost" @click="catDelete(c.id)">删除</UButton>
              </td>
            </tr>
            <tr v-if="!catList.length"><td colspan="4" class="py-8 text-center text-muted">暂无分类</td></tr>
          </tbody>
        </table>
      </UCard>
    </div>

    <!-- 标签管理 -->
    <div v-show="tab === 'tags'" class="mt-4">
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-semibold text-highlighted">标签管理</h2>
        <UButton icon="i-lucide-plus" @click="tagNew">新建标签</UButton>
      </div>

      <UCard v-if="tagEditing" class="mt-4">
        <div class="grid gap-4 md:grid-cols-2">
          <UFormField label="名称"><UInput v-model="tagForm.name" class="w-full" /></UFormField>
          <UFormField label="slug（留空自动）"><UInput v-model="tagForm.slug" class="w-full" /></UFormField>
        </div>
        <div class="mt-4 flex gap-2">
          <UButton @click="tagSubmit">保存</UButton>
          <UButton color="neutral" variant="ghost" @click="tagEditing = false">取消</UButton>
        </div>
      </UCard>

      <div class="mt-4 flex flex-wrap gap-2">
        <UCard v-for="t in tagList" :key="t.id" class="px-3 py-2">
          <div class="flex items-center gap-2 text-sm">
            <span>#{{ t.name }}</span>
            <UButton size="xs" color="neutral" variant="ghost" icon="i-lucide-pencil" @click="tagEdit(t)" />
            <UButton size="xs" color="error" variant="ghost" icon="i-lucide-trash-2" @click="tagDelete(t.id)" />
          </div>
        </UCard>
        <p v-if="!tagList.length" class="w-full py-8 text-center text-muted">暂无标签</p>
      </div>
    </div>
  </div>
</template>
