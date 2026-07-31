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
  <UContainer class="mx-auto max-w-4xl py-10 md:py-14">
    <!-- 终端风标题 -->
    <div class="page-head">
      <h1 class="page-title font-term">
        <span class="prompt">&gt;</span>
        <span>about</span>
        <span class="caret" aria-hidden="true">_</span>
        <span class="title-sub font-term">— 关于</span>
      </h1>
    </div>

    <!-- profile 终端面板 -->
    <section class="term-panel mt-8">
      <div class="panel-bar font-term">
        <span class="dots" aria-hidden="true"><i class="d-red" /><i class="d-gold" /><i class="d-bronze" /></span>
        <span class="bar-title">phonewave@lab: ~/about</span>
      </div>
      <div class="panel-body">
        <p class="cmd-line font-term"><span class="cmd">$</span> whoami</p>
        <div class="intro">
          <p>一名开发者，在这里记录技术与生活的碎片。</p>
          <p>关注后端、全栈工程，以及一切有意思的造物。这个站点本身就是我的试验场——从 Nuxt、Go 到 Docker 部署，一点点搭建起来。</p>
          <p>欢迎在下方留言，或通过链接找到我。</p>
        </div>
      </div>
    </section>

    <!-- 社交链接 -->
    <div v-if="config['social_github']" class="social-row mt-6">
      <a class="soc-btn font-term" :href="config['social_github']" target="_blank" rel="noopener">
        <UIcon name="i-lucide-github" />
        <span>GitHub</span>
        <span class="soc-arrow">↗</span>
      </a>
    </div>

    <!-- 作品集 -->
    <section v-if="projects.length" class="mt-16">
      <h2 class="section-title font-term">
        <span class="prompt">&gt;</span> projects <span class="title-sub">— 我的作品</span>
      </h2>
      <div class="mt-8 grid gap-6 md:grid-cols-2">
        <article v-for="p in projects" :key="p.id" class="proj-card">
          <div class="proj-head">
            <UIcon name="i-lucide-box" class="proj-icon" />
            <h3 class="proj-name">{{ p.name }}</h3>
          </div>
          <p v-if="p.description" class="proj-desc">{{ p.description }}</p>
          <div v-if="p.techStack" class="tech-chips">
            <span v-for="(t, i) in p.techStack.split(',')" :key="i" class="tech-chip font-term">{{ t.trim() }}</span>
          </div>
          <div class="proj-actions">
            <a v-if="p.demoUrl" class="tbtn primary font-term" :href="p.demoUrl" target="_blank" rel="noopener">
              <UIcon name="i-lucide-external-link" /> 演示
            </a>
            <a v-if="p.repoUrl" class="tbtn font-term" :href="p.repoUrl" target="_blank" rel="noopener">
              <UIcon name="i-lucide-github" /> 源码
            </a>
          </div>
        </article>
      </div>
    </section>

    <!-- 留言 FAB -->
    <button class="fab" aria-label="给我留言" @click="msgOpen = true">
      <UIcon name="i-lucide-mail" />
      <span class="fab-ping" aria-hidden="true" />
    </button>

    <UModal v-model:open="msgOpen" title="给我留言" description="留言只有站长可见">
      <template #body>
        <div v-if="done" class="space-y-4 py-4 text-center">
          <p class="font-term done-line"><span class="prompt">&gt;</span> message queued ✓</p>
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

<style scoped>
.page-head {
  padding-bottom: 1rem;
  border-bottom: 1px dashed var(--term-line);
}
.page-title {
  display: flex;
  align-items: baseline;
  gap: 0.4rem;
  font-size: 1.9rem;
  font-weight: 700;
  color: var(--ui-text-highlighted);
  letter-spacing: 0.03em;
}
.prompt { color: var(--term-gold); }
.caret { color: var(--term-red); animation: term-blink 1s steps(1) infinite; }
.title-sub { font-size: 0.95rem; color: var(--term-brown-soft); letter-spacing: 0.08em; }
@keyframes term-blink { 0%, 50% { opacity: 1; } 50.01%, 100% { opacity: 0; } }

/* 终端面板 */
.term-panel {
  background: var(--term-glass);
  border: 1px solid var(--term-line);
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 6px 24px rgba(120, 80, 20, 0.1);
}
.panel-bar {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.55rem 0.9rem;
  background: linear-gradient(to right, rgba(240, 180, 41, 0.14), rgba(230, 207, 159, 0.18));
  border-bottom: 1px solid var(--term-line);
}
.dots { display: inline-flex; gap: 0.35rem; }
.dots i { width: 0.7rem; height: 0.7rem; border-radius: 999px; display: inline-block; }
.d-red { background: var(--term-red); }
.d-gold { background: var(--term-gold-br); }
.d-bronze { background: var(--term-brown-soft); }
.bar-title { font-size: 0.78rem; color: var(--term-brown-soft); letter-spacing: 0.04em; }
.panel-body { padding: 1.3rem 1.4rem; }
.cmd-line { font-size: 0.9rem; color: var(--term-gold); margin-bottom: 0.5rem; }
.cmd-line .cmd { margin-right: 0.4rem; }
.intro { display: flex; flex-direction: column; gap: 0.6rem; line-height: 1.75; color: var(--ui-text-muted); }

/* 社交按钮 */
.social-row { display: flex; flex-wrap: wrap; gap: 0.6rem; }
.soc-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  font-size: 0.82rem;
  letter-spacing: 0.05em;
  padding: 0.45rem 0.9rem;
  color: var(--term-brown);
  background: var(--term-glass);
  border: 1px solid var(--term-line);
  border-radius: 6px;
  text-decoration: none;
  transition: all 0.18s ease;
}
.soc-btn:hover {
  border-color: var(--term-gold);
  color: var(--term-gold);
  box-shadow: 0 4px 14px rgba(217, 144, 23, 0.18);
}
.soc-arrow { font-size: 0.75rem; opacity: 0.7; }

/* 区块标题 */
.section-title {
  display: flex;
  align-items: baseline;
  gap: 0.4rem;
  font-size: 1.4rem;
  font-weight: 700;
  color: var(--ui-text-highlighted);
}

/* 作品卡 */
.proj-card {
  display: flex;
  flex-direction: column;
  gap: 0.7rem;
  padding: 1.2rem 1.3rem;
  background: var(--term-glass);
  border: 1px solid var(--term-line);
  border-radius: 8px;
  transition: transform 0.18s ease, border-color 0.18s ease, box-shadow 0.18s ease;
}
.proj-card:hover {
  transform: translateY(-3px);
  border-color: var(--term-gold);
  box-shadow: 0 8px 28px rgba(217, 144, 23, 0.2);
}
.proj-head { display: flex; align-items: center; gap: 0.55rem; }
.proj-icon { font-size: 1.15rem; color: var(--term-gold); }
.proj-name { font-size: 1.15rem; font-weight: 700; color: var(--ui-text-highlighted); }
.proj-desc { font-size: 0.88rem; line-height: 1.65; color: var(--ui-text-muted); }
.tech-chips { display: flex; flex-wrap: wrap; gap: 0.4rem; }
.tech-chip {
  font-size: 0.66rem;
  letter-spacing: 0.06em;
  padding: 0.15rem 0.5rem;
  color: var(--term-brown);
  background: rgba(240, 180, 41, 0.1);
  border: 1px solid var(--term-line);
  border-radius: 3px;
}
.proj-actions { display: flex; gap: 0.6rem; margin-top: auto; padding-top: 0.3rem; }
.tbtn {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  font-size: 0.76rem;
  letter-spacing: 0.05em;
  padding: 0.4rem 0.8rem;
  color: var(--term-brown);
  background: transparent;
  border: 1px solid var(--term-line);
  border-radius: 5px;
  text-decoration: none;
  transition: all 0.16s ease;
}
.tbtn:hover { border-color: var(--term-gold); color: var(--term-gold); }
.tbtn.primary { color: #fff; background: var(--term-gold); border-color: var(--term-gold); }
.tbtn.primary:hover { background: var(--term-gold-br); border-color: var(--term-gold-br); color: #fff; }

/* 留言 FAB */
.fab {
  position: fixed;
  right: 1.5rem;
  bottom: 1.5rem;
  z-index: 50;
  width: 3.5rem;
  height: 3.5rem;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 1.4rem;
  color: #fff;
  background: linear-gradient(135deg, var(--term-gold-br), var(--term-gold));
  border: none;
  border-radius: 999px;
  cursor: pointer;
  box-shadow: 0 6px 20px rgba(217, 144, 23, 0.45);
  transition: transform 0.18s ease, box-shadow 0.18s ease;
}
.fab:hover { transform: translateY(-2px) scale(1.04); box-shadow: 0 10px 26px rgba(217, 144, 23, 0.55); }
.fab-ping {
  position: absolute;
  inset: 0;
  border-radius: 999px;
  border: 2px solid var(--term-gold-br);
  animation: term-ping 2s ease-out infinite;
}
@keyframes term-ping {
  0% { transform: scale(1); opacity: 0.7; }
  80%, 100% { transform: scale(1.5); opacity: 0; }
}

.done-line { font-size: 0.9rem; letter-spacing: 0.05em; color: var(--term-gold); }
</style>
