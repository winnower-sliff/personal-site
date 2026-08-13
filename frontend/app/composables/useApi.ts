export const useApiBase = () => {
  const config = useRuntimeConfig()
  return import.meta.server ? config.apiBase : config.public.apiBase
}

interface BlogBootstrap {
  categories: Category[]
  tags: Tag[]
  archive: ArchiveItem[]
}

export const useBlogMeta = () => {
  const categories = useState<Category[]>('blog-categories', () => [])
  const tags = useState<Tag[]>('blog-tags', () => [])
  const archive = useState<ArchiveItem[]>('blog-archive', () => [])
  const base = useApiBase()
  const { data } = useFetch<ApiResponse<BlogBootstrap>>('/blog/bootstrap', {
    baseURL: base,
    key: 'blog-bootstrap',
  })
  watchEffect(() => {
    const d = data.value?.data
    if (d) {
      categories.value = d.categories ?? []
      tags.value = d.tags ?? []
      archive.value = d.archive ?? []
    }
  })
  return { categories, tags, archive }
}

export const useArchive = () => {
  const { archive } = useBlogMeta()
  return archive
}
