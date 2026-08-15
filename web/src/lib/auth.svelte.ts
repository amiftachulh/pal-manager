interface AuthState {
  isLoading: boolean
  isAuthenticated: boolean
  token: string | null
}

export const auth = $state<AuthState>({
  isLoading: true,
  isAuthenticated: false,
  token: null,
})

export async function initAuth() {
  const token = localStorage.getItem("token")
  if (!token) {
    auth.isLoading = false
    return
  }

  try {
    const res = await fetch("/api/auth/check", {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })

    if (!res.ok) {
      if (res.status === 401) {
        localStorage.removeItem("token")
        return
      }
      throw new Error("Check auth failed")
    }

    auth.isAuthenticated = true
    auth.token = token
  } catch {
    localStorage.removeItem("token")
  } finally {
    auth.isLoading = false
  }
}

export function logout() {
  localStorage.removeItem("token")
  auth.isAuthenticated = false
  auth.token = null
}
