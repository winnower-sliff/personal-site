export const useApiBase = () => {
  const config = useRuntimeConfig()
  return import.meta.server ? config.apiBase : config.public.apiBase
}

export const useConfigValue = () => {
  return useFetch<ApiResponse<SiteConfigMap>>('/config', {
    baseURL: useApiBase(),
  })
}
