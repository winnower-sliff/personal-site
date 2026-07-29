<script setup lang="ts">
const base = useApiBase()
const { data } = await useFetch<ApiResponse<{ list: Project[] }>>('/projects', { baseURL: base })
const projects = computed(() => data.value?.data.list ?? [])
useHead({ title: '项目' })
</script>

<template>
  <UContainer class="py-12">
    <h1 class="text-3xl font-bold text-highlighted">项目</h1>
    <p class="mt-2 text-muted">这是我做过的一些项目</p>

    <div v-if="projects.length" class="mt-8 grid gap-6 md:grid-cols-2">
      <UCard v-for="p in projects" :key="p.id">
        <h3 class="text-lg font-semibold text-highlighted">{{ p.name }}</h3>
        <p class="mt-2 text-sm text-muted">{{ p.description }}</p>
        <div v-if="p.techStack" class="mt-3 flex flex-wrap gap-1">
          <UBadge v-for="(t, i) in p.techStack.split(',')" :key="i" color="neutral" variant="subtle" size="sm">{{ t.trim() }}</UBadge>
        </div>
        <div class="mt-4 flex gap-3 text-sm">
          <UButton v-if="p.demoUrl" :to="p.demoUrl" target="_blank" size="xs" icon="i-lucide-external-link">演示</UButton>
          <UButton v-if="p.repoUrl" :to="p.repoUrl" target="_blank" size="xs" color="neutral" variant="outline" icon="i-lucide-github">源码</UButton>
        </div>
      </UCard>
    </div>
    <p v-else class="py-16 text-center text-muted">暂无项目</p>
  </UContainer>
</template>
