<script setup lang="ts">
const { logout } = useAuth()
const route = useRoute()
const nav = [
  { label: '仪表盘', to: '/admin', icon: 'i-lucide-layout-dashboard' },
  { label: '文章', to: '/admin/posts', icon: 'i-lucide-file-text' },
  { label: '项目', to: '/admin/projects', icon: 'i-lucide-folder' },
  { label: '友链', to: '/admin/links', icon: 'i-lucide-link' },
  { label: '分类', to: '/admin/categories', icon: 'i-lucide-folder-tree' },
  { label: '标签', to: '/admin/tags', icon: 'i-lucide-tag' },
  { label: '设置', to: '/admin/settings', icon: 'i-lucide-settings' },
]
const isActive = (to: string) => route.path === to || (to !== '/admin' && route.path.startsWith(to))
</script>

<template>
  <div class="flex min-h-screen bg-muted/30">
    <aside class="hidden w-56 flex-col border-r border-default bg-default md:flex">
      <div class="flex h-16 items-center justify-center border-b border-default font-bold text-primary">管理后台</div>
      <nav class="flex-1 space-y-1 p-3">
        <UButton
          v-for="n in nav"
          :key="n.to"
          :to="n.to"
          :icon="n.icon"
          color="neutral"
          :variant="isActive(n.to) ? 'soft' : 'ghost'"
          class="w-full justify-start"
        >
          {{ n.label }}
        </UButton>
      </nav>
      <div class="space-y-1 border-t border-default p-3">
        <UButton icon="i-lucide-home" to="/" color="neutral" variant="ghost" class="w-full justify-start">回前台</UButton>
        <UButton icon="i-lucide-log-out" color="error" variant="ghost" class="w-full justify-start" @click="logout">退出登录</UButton>
      </div>
    </aside>
    <main class="flex-1 overflow-auto">
      <div class="border-b border-default bg-default px-6 py-3 font-bold text-primary md:hidden">管理后台</div>
      <slot />
    </main>
  </div>
</template>
