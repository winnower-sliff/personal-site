export interface TocItem {
  id: string
  text: string
  level: number
}

function slugify(text: string): string {
  return text
    .trim()
    .toLowerCase()
    .replace(/\s+/g, '-')
    .replace(/[^\w\u4e00-\u9fa5-]/g, '')
}

export function useToc(container: string = 'article.prose') {
  const items = ref<TocItem[]>([])
  const activeId = ref('')
  let observer: IntersectionObserver | null = null

  function bind() {
    observer?.disconnect()
    if (!items.value.length) return
    observer = new IntersectionObserver(
      (entries) => {
        const visible = entries.filter((e) => e.isIntersecting)
        if (visible.length) activeId.value = (visible[0].target as HTMLElement).id
      },
      { rootMargin: '0px 0px -72% 0px', threshold: [0, 1] }
    )
    items.value.forEach((i) => {
      const el = document.getElementById(i.id)
      if (el) observer!.observe(el)
    })
  }

  async function build() {
    await nextTick()
    const root = document.querySelector(container)
    if (!root) return
    const heads = Array.from(root.querySelectorAll<HTMLElement>('h2, h3'))
    const seen = new Map<string, number>()
    items.value = heads.map((h) => {
      let id = h.id || slugify(h.textContent || '')
      if (seen.has(id)) {
        const n = (seen.get(id) || 0) + 1
        seen.set(id, n)
        id = `${id}-${n}`
      } else {
        seen.set(id, 0)
      }
      h.id = id
      return { id, text: h.textContent || '', level: h.tagName === 'H2' ? 2 : 3 }
    })
    if (items.value.length) activeId.value = items.value[0].id
    bind()
  }

  function scrollTo(id: string) {
    const el = document.getElementById(id)
    if (!el) return
    const y = el.getBoundingClientRect().top + window.scrollY - 80
    window.scrollTo({ top: y, behavior: 'smooth' })
    activeId.value = id
  }

  onBeforeUnmount(() => observer?.disconnect())

  return { items, activeId, build, scrollTo }
}
