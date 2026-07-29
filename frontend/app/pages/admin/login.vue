<script setup lang="ts">
definePageMeta({ layout: false })
const { login } = useAuth()
const router = useRouter()
const username = ref('admin')
const password = ref('')
const loading = ref(false)
const errMsg = ref('')

const onSubmit = async () => {
  loading.value = true
  errMsg.value = ''
  try {
    await login(username.value, password.value)
    router.push('/admin')
  } catch (e: any) {
    errMsg.value = e?.data?.message || '登录失败'
  } finally {
    loading.value = false
  }
}
useHead({ title: '登录 - 管理后台' })
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-muted/30 px-4">
    <UCard class="w-full max-w-sm">
      <div class="mb-6 text-center">
        <h1 class="text-2xl font-bold text-highlighted">管理后台</h1>
        <p class="mt-1 text-sm text-muted">登录以管理内容</p>
      </div>
      <form class="space-y-4" @submit.prevent="onSubmit">
        <UFormField label="用户名">
          <UInput v-model="username" class="w-full" />
        </UFormField>
        <UFormField label="密码">
          <UInput v-model="password" type="password" class="w-full" />
        </UFormField>
        <p v-if="errMsg" class="text-sm text-error">{{ errMsg }}</p>
        <UButton type="submit" :loading="loading" block>登录</UButton>
      </form>
    </UCard>
  </div>
</template>
