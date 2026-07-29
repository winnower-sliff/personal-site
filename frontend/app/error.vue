<script setup lang="ts">
import type { NuxtError } from '#app'

defineProps<{ error: NuxtError }>()

const handleError = () => clearError({ redirect: '/' })
</script>

<template>
  <UApp>
    <div class="flex min-h-screen flex-col items-center justify-center text-center">
      <p class="text-7xl font-extrabold text-primary">{{ error.statusCode || 500 }}</p>
      <p class="mt-4 text-lg text-muted">{{ error.statusMessage || '页面出错了' }}</p>
      <UButton class="mt-8" icon="i-lucide-home" @click="handleError">返回首页</UButton>
    </div>
  </UApp>
</template>
