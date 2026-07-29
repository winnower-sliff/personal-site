<script setup lang="ts">
definePageMeta({ layout: 'admin' })
const { restore } = useAuth()
restore()
const { data } = useAsyncData('admin-settings', () => adminFetch<Record<string, string>>('/admin/settings'))

const form = reactive({
  hero_title: '',
  hero_subtitle: '',
  site_author: '',
  site_description: '',
  social_github: '',
  about: '',
})
const saving = ref(false)

watch(() => data.value?.data, (m) => {
  if (!m) return
  ;(Object.keys(form) as (keyof typeof form)[]).forEach((k) => {
    form[k] = m[k] || ''
  })
}, { immediate: true })

const onSave = async () => {
  saving.value = true
  try {
    await adminFetch('/admin/settings', { method: 'PUT', body: { ...form } })
    alert('保存成功')
  } catch (e: any) {
    alert(e?.data?.message || '保存失败')
  } finally {
    saving.value = false
  }
}
useHead({ title: '站点设置 - 管理后台' })
</script>

<template>
  <div class="p-6">
    <h1 class="text-2xl font-bold text-highlighted">站点设置</h1>

    <UCard class="mt-4 max-w-2xl">
      <div class="space-y-4">
        <UFormField label="首页主标题（hero_title）"><UInput v-model="form.hero_title" class="w-full" /></UFormField>
        <UFormField label="首页副标题（hero_subtitle）"><UInput v-model="form.hero_subtitle" class="w-full" /></UFormField>
        <UFormField label="作者名（site_author）"><UInput v-model="form.site_author" class="w-full" /></UFormField>
        <UFormField label="站点描述（site_description）"><UInput v-model="form.site_description" class="w-full" /></UFormField>
        <UFormField label="GitHub（social_github）"><UInput v-model="form.social_github" class="w-full" /></UFormField>
        <UFormField label="关于（about，支持 Markdown）"><UTextarea v-model="form.about" :rows="6" class="w-full" /></UFormField>
        <UButton :loading="saving" @click="onSave">保存设置</UButton>
      </div>
    </UCard>
  </div>
</template>
