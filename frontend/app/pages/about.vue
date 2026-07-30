<script setup lang="ts">
const base = useApiBase()
const { data: configData } = await useFetch<ApiResponse<SiteConfigMap>>('/config', { baseURL: base })
const config = computed(() => configData.value?.data ?? {})
const aboutHtml = computed(() => renderMarkdown(config.value['about'] || ''))

const form = reactive({ name: '', email: '', content: '' })
const submitting = ref(false)
const done = ref(false)

const submit = async () => {
  if (!form.name.trim() || !form.content.trim()) {
    alert('昵称和内容必填')
    return
  }
  submitting.value = true
  try {
    await $fetch('/messages', { baseURL: base, method: 'POST', body: form })
    form.name = ''
    form.email = ''
    form.content = ''
    done.value = true
  } catch (e: any) {
    alert(e?.data?.message || '提交失败')
  } finally {
    submitting.value = false
  }
}

useHead({ title: '关于' })
</script>

<template>
  <UContainer class="max-w-3xl py-12">
    <h1 class="text-3xl font-bold text-highlighted">关于我</h1>
    <div class="prose prose-primary dark:prose-invert mt-8 max-w-none" v-html="aboutHtml" />
    <div v-if="config['social_github']" class="mt-8">
      <UButton :to="config['social_github']" target="_blank" color="neutral" variant="outline" icon="i-lucide-github">GitHub</UButton>
    </div>

    <section class="mt-12">
      <h2 class="text-2xl font-bold text-highlighted">给我留言</h2>
      <p class="mt-1 text-sm text-muted">留言只有站长可见。</p>
      <UCard class="mt-4">
        <div v-if="done" class="space-y-2 text-center">
          <p class="font-medium text-highlighted">留言已提交，感谢你的反馈！</p>
          <UButton size="sm" color="neutral" variant="ghost" @click="done = false">再写一条</UButton>
        </div>
        <div v-else class="space-y-3">
          <div class="grid gap-2 sm:grid-cols-2">
            <UInput v-model="form.name" placeholder="昵称 *" />
            <UInput v-model="form.email" placeholder="邮箱（选填）" />
          </div>
          <UTextarea v-model="form.content" :rows="4" placeholder="想对我说的话..." class="w-full" />
          <div class="flex justify-end">
            <UButton :loading="submitting" icon="i-lucide-send" @click="submit">提交留言</UButton>
          </div>
        </div>
      </UCard>
    </section>
  </UContainer>
</template>
