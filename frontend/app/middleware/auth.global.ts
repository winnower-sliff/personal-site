export default defineNuxtRouteMiddleware((to) => {
  if (!to.path.startsWith('/admin') || to.path === '/admin/login') return
  const token = useAuthToken()
  if (import.meta.client && !token.value) {
    token.value = localStorage.getItem('admin_token')
  }
  if (!token.value) {
    return navigateTo('/admin/login')
  }
})
