<script setup lang="ts">
const router = useRouter()

const keyword = ref('')
const goSearch = () => {
  const q = keyword.value.trim()
  router.push(q ? `/blog?q=${encodeURIComponent(q)}` : '/blog')
}

useHead({ title: '主页' })
</script>

<template>
  <div>
    <UContainer class="flex min-h-[calc(100vh-4rem)] flex-col items-center justify-center py-24 text-center">
      <h1 class="text-4xl font-extrabold tracking-tight text-highlighted sm:text-6xl">
        H3ll0 w0rld$
      </h1>
      <p class="mx-auto mt-6 max-w-2xl text-lg text-muted">
        31 P5Y C0N6R00
      </p>
      <form class="mt-10 w-full max-w-xl" @submit.prevent="goSearch">
        <UInput v-model="keyword" icon="i-lucide-search" placeholder="搜索文章..." size="xl" class="w-full" />
      </form>
    </UContainer>
  </div>
</template>
