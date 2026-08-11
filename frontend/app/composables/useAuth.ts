import type { ApiResponse } from '~/types'

export const useAuthToken = () => useState<string | null>('admin_token', () => null)

export const useAuth = () => {
  const token = useAuthToken()
  const base = useApiBase()

  const restore = () => {
    if (import.meta.client && !token.value) {
      token.value = localStorage.getItem('admin_token')
    }
  }
  const login = async (username: string, password: string) => {
    const res = await $fetch<ApiResponse<{ token: string; username: string; nickname: string }>>('/auth/login', {
      baseURL: base,
      method: 'POST',
      body: { username, password },
    })
    token.value = res.data.token
    if (import.meta.client) localStorage.setItem('admin_token', res.data.token)
    return res.data
  }
  const logout = () => {
    token.value = null
    if (import.meta.client) localStorage.removeItem('admin_token')
    navigateTo('/admin/login')
  }
  return { token, login, logout, restore }
}

export function adminFetch<T = any>(url: string, opts: any = {}): Promise<ApiResponse<T>> {
  const token = useAuthToken()
  const base = useApiBase()
  return $fetch<ApiResponse<T>>(url, {
    baseURL: base,
    headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
    ...opts,
    onResponseError({ response }) {
      if (response.status === 401) {
        useAuth().logout()
        return
      }
      if (import.meta.client) {
        const msg = (response._data as { message?: string } | undefined)?.message || '请求失败'
        useToast().add({ title: msg, color: 'error', icon: 'i-lucide-circle-alert' })
      }
    },
  })
}
