import { toast } from "svelte-sonner"
import { auth } from "./auth.svelte"

export async function privateApi(url: string, options: RequestInit = {}): Promise<Response> {
  const { headers, ...rest } = options

  const res = await fetch(url, {
    ...rest,
    headers: {
      ...headers,
      Authorization: `Bearer ${auth.token}`,
    },
  })

  if (res.status === 401) {
    toast.warning("Session expired. Please log in again.")
    auth.isAuthenticated = false
    auth.token = null
  }

  return res
}
