<script setup lang="ts">
const props = defineProps<{ targetType: string; targetId: number }>()
const base = useApiBase()

const { data, refresh } = await useFetch<ApiResponse<{ list: Comment[] }>>('/comments', {
  baseURL: base,
  query: { targetType: props.targetType, targetId: props.targetId },
})

const list = computed(() => data.value?.data.list ?? [])

interface CommentNode extends Comment { children: Comment[] }
const tree = computed<CommentNode[]>(() => {
  const map = new Map<number, CommentNode>()
  const roots: CommentNode[] = []
  list.value.forEach((c) => map.set(c.id, { ...c, children: [] }))
  list.value.forEach((c) => {
    const node = map.get(c.id)!
    if (c.parentId && map.has(c.parentId)) {
      map.get(c.parentId)!.children.push(node)
    } else {
      roots.push(node)
    }
  })
  return roots
})

const form = reactive({ nickname: '', email: '', content: '' })
const replyTo = ref<Comment | null>(null)
const submitting = ref(false)

const submit = async () => {
  if (!form.nickname.trim() || !form.content.trim()) {
    alert('昵称和内容必填')
    return
  }
  submitting.value = true
  try {
    await $fetch('/comments', {
      baseURL: base,
      method: 'POST',
      body: {
        targetType: props.targetType,
        targetId: props.targetId,
        parentId: replyTo.value?.id ?? undefined,
        nickname: form.nickname,
        email: form.email,
        content: form.content,
      },
    })
    form.content = ''
    replyTo.value = null
    await refresh()
  } catch (e: any) {
    alert(e?.data?.message || '提交失败')
  } finally {
    submitting.value = false
  }
}

const reply = (c: Comment) => {
  replyTo.value = c
  form.content = `@${c.nickname} `
}
</script>

<template>
  <section class="mt-12">
    <h2 class="text-2xl font-bold text-highlighted">评论</h2>

    <UCard class="mt-4">
      <div class="space-y-3">
        <div v-if="replyTo" class="flex items-center justify-between text-sm text-muted">
          <span>回复 @{{ replyTo.nickname }}</span>
          <UButton size="xs" color="neutral" variant="ghost" icon="i-lucide-x" @click="replyTo = null; form.content = ''" />
        </div>
        <div class="grid gap-2 sm:grid-cols-2">
          <UInput v-model="form.nickname" placeholder="昵称 *" />
          <UInput v-model="form.email" placeholder="邮箱（选填，不公开）" />
        </div>
        <UTextarea v-model="form.content" :rows="3" placeholder="说点什么..." class="w-full" />
        <div class="flex justify-end">
          <UButton :loading="submitting" icon="i-lucide-send" @click="submit">发表评论</UButton>
        </div>
      </div>
    </UCard>

    <div v-if="tree.length" class="mt-6 space-y-4">
      <div v-for="c in tree" :key="c.id" class="rounded border border-default p-4">
        <div class="flex items-center gap-2 text-sm">
          <span class="font-medium text-highlighted">{{ c.nickname }}</span>
          <span class="text-muted">{{ formatDate(c.createdAt) }}</span>
        </div>
        <p class="mt-2 whitespace-pre-wrap text-sm">{{ c.content }}</p>
        <UButton size="xs" color="neutral" variant="ghost" icon="i-lucide-message-circle" @click="reply(c)">回复</UButton>
        <div v-if="c.children?.length" class="mt-3 space-y-3 border-l border-default pl-4">
          <div v-for="r in c.children" :key="r.id">
            <div class="flex items-center gap-2 text-sm">
              <span class="font-medium text-highlighted">{{ r.nickname }}</span>
              <span class="text-muted">{{ formatDate(r.createdAt) }}</span>
            </div>
            <p class="mt-1 whitespace-pre-wrap text-sm">{{ r.content }}</p>
          </div>
        </div>
      </div>
    </div>
    <p v-else class="mt-6 text-center text-muted">暂无评论，快来抢沙发</p>
  </section>
</template>
