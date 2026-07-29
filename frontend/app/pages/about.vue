<script setup lang="ts">
const base = useApiBase()
const { data: configData } = await useFetch<ApiResponse<SiteConfigMap>>('/config', { baseURL: base })
const config = computed(() => configData.value?.data ?? {})
const aboutHtml = computed(() => renderMarkdown(config.value['about'] || ''))
useHead({ title: '关于' })
</script>

<template>
  <UContainer class="max-w-3xl py-12">
    <h1 class="text-3xl font-bold text-highlighted">关于我</h1>
    <div class="prose prose-primary dark:prose-invert mt-8 max-w-none" v-html="aboutHtml" />
    <div v-if="config['social_github']" class="mt-8">
      <UButton :to="config['social_github']" target="_blank" color="neutral" variant="outline" icon="i-lucide-github">GitHub</UButton>
    </div>
  </UContainer>
</template>
