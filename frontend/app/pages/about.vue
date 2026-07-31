<script setup lang="ts">
const base = useApiBase()
const { data: projectsData } = await useFetch<ApiResponse<{ list: Project[] }>>('/projects', { baseURL: base })
const { data: configData } = await useFetch<ApiResponse<SiteConfigMap>>('/config', { baseURL: base })

const projects = computed(() => projectsData.value?.data.list ?? [])
const config = computed(() => configData.value?.data ?? {})

const msgOpen = ref(false)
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
  <UContainer class="mx-auto max-w-3xl py-16 text-center">
    <h1 class="text-3xl font-bold text-highlighted">关于我</h1>
    <div class="mt-6 space-y-4 leading-relaxed text-muted">
      <p>这里是关于我的介绍，请直接编辑 about.vue 填写内容。</p>
      <p>可以写你的兴趣、经历、联系方式等。</p>
    </div>

    <div v-if="config['social_github']" class="mt-8 flex justify-center gap-3">
      <UButton :to="config['social_github']" target="_blank" color="neutral" variant="outline" icon="i-lucide-github">GitHub</UButton>
    </div>

    <section v-if="projects.length" class="mt-16 text-left">
      <h2 class="text-center text-2xl font-bold text-highlighted">我的作品</h2>
      <div class="mt-8 grid gap-6 md:grid-cols-2">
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
    </section>

    <UButton
      class="fixed bottom-6 right-6 z-50 size-14 items-center justify-center rounded-full p-0 shadow-lg"
      icon="i-lucide-mail"
      aria-label="给我留言"
      @click="msgOpen = true"
    />

    <UModal v-model:open="msgOpen" title="给我留言" description="留言只有站长可见">
      <template #body>
        <div v-if="done" class="space-y-4 py-4 text-center">
          <p class="font-medium text-highlighted">留言已提交，感谢你的反馈！</p>
          <UButton size="sm" color="neutral" variant="ghost" @click="done = false; msgOpen = false">关闭</UButton>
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
      </template>
    </UModal>
  </UContainer>
</template>
