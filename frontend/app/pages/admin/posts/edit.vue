<script setup lang="ts">
definePageMeta({ layout: 'admin' })
const { restore } = useAuth()
restore()
const route = useRoute()
const router = useRouter()

const id = computed(() => (route.query.id ? Number(route.query.id) : null))
const isEdit = computed(() => !!id.value)

const form = reactive({
  title: '',
  slug: '',
  summary: '',
  content: '',
  cover: '',
  categoryId: null as number | null,
  tagIds: [] as number[],
  status: 'draft',
  isTop: false,
})
const categories = ref<Category[]>([])
const tags = ref<Tag[]>([])
const loading = ref(false)
const saving = ref(false)
const uploading = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

onMounted(async () => {
  const [cr, tr] = await Promise.all([
    adminFetch<{ list: Category[] }>('/admin/categories'),
    adminFetch<{ list: Tag[] }>('/admin/tags'),
  ])
  categories.value = cr.data.list
  tags.value = tr.data.list
  if (isEdit.value) {
    loading.value = true
    try {
      const pr = await adminFetch<Post>(`/admin/posts/${id.value}`)
      Object.assign(form, {
        title: pr.data.title,
        slug: pr.data.slug,
        summary: pr.data.summary,
        content: pr.data.content || '',
        cover: pr.data.cover,
        categoryId: pr.data.categoryId ?? null,
        tagIds: (pr.data.tags || []).map(t => t.id),
        status: pr.data.status,
        isTop: pr.data.isTop,
      })
    } finally {
      loading.value = false
    }
  }
})

const preview = computed(() => renderMarkdown(form.content))

const onSave = async () => {
  if (!form.title) {
    alert('请输入标题')
    return
  }
  saving.value = true
  try {
    if (isEdit.value) {
      await adminFetch(`/admin/posts/${id.value}`, { method: 'PUT', body: form })
    } else {
      await adminFetch('/admin/posts', { method: 'POST', body: form })
    }
    router.push('/admin/posts')
  } catch (e: any) {
    alert(e?.data?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

const onFileChange = async (e: Event) => {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return
  uploading.value = true
  try {
    const fd = new FormData()
    fd.append('file', file)
    const res = await adminFetch<{ url: string }>('/admin/upload', { method: 'POST', body: fd })
    form.cover = res.data.url
  } catch (err: any) {
    alert(err?.data?.message || '上传失败')
  } finally {
    uploading.value = false
    target.value = ''
  }
}

useHead({ title: () => `${isEdit.value ? '编辑' : '新建'}文章 - 管理后台` })
</script>

<template>
  <div class="p-6">
    <div class="flex items-center gap-3">
      <UButton to="/admin/posts" icon="i-lucide-arrow-left" color="neutral" variant="ghost" />
      <h1 class="text-2xl font-bold text-highlighted">{{ isEdit ? '编辑文章' : '新建文章' }}</h1>
    </div>

    <div v-if="loading" class="py-12 text-center text-muted">加载中...</div>
    <div v-else class="mt-6 grid gap-6 lg:grid-cols-3">
      <div class="space-y-4 lg:col-span-2">
        <UFormField label="标题"><UInput v-model="form.title" class="w-full" /></UFormField>
        <UFormField label="摘要"><UTextarea v-model="form.summary" :rows="2" class="w-full" /></UFormField>
        <UFormField label="正文（Markdown）">
          <div class="grid grid-cols-2 gap-2">
            <UTextarea v-model="form.content" :rows="22" class="w-full font-mono text-sm" />
            <div class="prose prose-sm dark:prose-invert max-h-[520px] max-w-none overflow-auto rounded border border-default p-3" v-html="preview" />
          </div>
        </UFormField>
      </div>

      <div class="space-y-4">
        <UCard>
          <div class="space-y-4">
            <UFormField label="状态">
              <USelectMenu
                v-model="form.status"
                :items="[{ label: '草稿', value: 'draft' }, { label: '发布', value: 'published' }]"
                value-key="value"
                class="w-full"
              />
            </UFormField>
            <UFormField label="置顶">
              <USwitch v-model="form.isTop" />
            </UFormField>
            <UButton :loading="saving" block @click="onSave">{{ isEdit ? '保存修改' : '创建文章' }}</UButton>
          </div>
        </UCard>
        <UCard>
          <div class="space-y-4">
            <UFormField label="slug（URL，留空自动）"><UInput v-model="form.slug" class="w-full" /></UFormField>
            <UFormField label="分类">
              <USelectMenu v-model="form.categoryId" :items="categories" value-key="id" option-attribute="name" placeholder="选择分类" class="w-full" />
            </UFormField>
            <UFormField label="标签">
              <USelectMenu v-model="form.tagIds" :items="tags" value-key="id" option-attribute="name" multiple placeholder="选择标签" class="w-full" />
            </UFormField>
            <UFormField label="封面">
              <div class="space-y-2">
                <div v-if="form.cover" class="relative">
                  <img :src="form.cover" alt="封面预览" class="h-32 w-full rounded border border-default object-cover" />
                  <UButton icon="i-lucide-x" size="xs" color="error" variant="solid" class="absolute right-1 top-1" aria-label="移除封面" @click="form.cover = ''" />
                </div>
                <div class="flex gap-2">
                  <UInput v-model="form.cover" placeholder="封面 URL 或点上传" class="flex-1" />
                  <UButton icon="i-lucide-upload" color="neutral" variant="outline" :loading="uploading" @click="fileInput?.click()">上传</UButton>
                </div>
                <input ref="fileInput" type="file" accept="image/*" class="hidden" @change="onFileChange" />
              </div>
            </UFormField>
          </div>
        </UCard>
      </div>
    </div>
  </div>
</template>
