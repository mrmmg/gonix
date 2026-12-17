import { onMounted, ref, type Ref } from "vue"

import { ApiError } from "@/api/client"

/** Load data once, and keep the three states every screen shows: loading, error, ready. */
export function useLoad<T>(fetcher: () => Promise<T>): { data: Ref<T | null>; loading: Ref<boolean>; error: Ref<string>; reload: () => Promise<void> } {
  const data = ref<T | null>(null) as Ref<T | null>
  const loading = ref(true)
  const error = ref("")
  async function reload() {
    loading.value = true
    error.value = ""
    try {
      data.value = await fetcher()
    } catch (e) {
      error.value = e instanceof ApiError ? e.message : "Something went wrong."
    } finally {
      loading.value = false
    }
  }
  onMounted(reload)
  return { data, loading, error, reload }
}
