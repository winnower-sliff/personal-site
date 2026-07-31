export interface ApiResponse<T> {
  code: number
  message: string
  data: T
}

export interface Paginated<T> {
  list: T[]
  total: number
  page: number
  size: number
}

export interface Category {
  id: number
  name: string
  slug: string
  description: string
  sort: number
}

export interface Tag {
  id: number
  name: string
  slug: string
  count?: number
}

export interface ArchiveItem {
  id: number
  title: string
  slug: string
  publishedAt: string
  category: string
}

export interface Post {
  id: number
  title: string
  slug: string
  summary: string
  content?: string
  cover: string
  categoryId?: number
  category?: Category
  tags?: Tag[]
  status: string
  isTop: boolean
  views: number
  publishedAt: string
  createdAt: string
  updatedAt: string
}

export interface Project {
  id: number
  name: string
  description: string
  cover: string
  techStack: string
  demoUrl: string
  repoUrl: string
  sort: number
}

export interface Link {
  id: number
  name: string
  url: string
  description: string
  logo: string
}

export type SiteConfigMap = Record<string, string>

export interface Comment {
  id: number
  targetType: string
  targetId: number
  parentId?: number | null
  nickname: string
  email: string
  content: string
  status: string
  ip: string
  createdAt: string
}

export interface Message {
  id: number
  name: string
  email: string
  content: string
  ip: string
  isRead: boolean
  createdAt: string
}
