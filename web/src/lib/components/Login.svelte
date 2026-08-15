<script lang="ts">
  import palworldLogo from "$assets/palworld.webp"
  import Input from "./ui/Input.svelte"
  import Button from "./ui/Button.svelte"
  import IconEye from "./icons/IconEye.svelte"
  import IconEyeOff from "./icons/IconEyeOff.svelte"
  import { auth } from "$lib/auth.svelte"

  let password = $state("")
  let showPassword = $state(false)
  let pending = $state(false)
  let error = $state<string | null>(null)

  async function handleSubmit(e: Event) {
    e.preventDefault()
    pending = true
    error = null

    try {
      const res = await fetch("/api/auth/login", {
        method: "POST",
        body: JSON.stringify({ password }),
      })

      if (!res.ok) {
        if (res.status === 401) {
          throw new Error("Incorrect password")
        }
        throw new Error("Login failed")
      }

      const data = (await res.json()) as { token: string }

      auth.isAuthenticated = true
      auth.token = data.token
      localStorage.setItem("token", data.token)
    } catch (err) {
      error = err instanceof Error ? err.message : "An unknown error occurred"
    } finally {
      pending = false
    }
  }
</script>

<div class="flex min-h-svh items-center justify-center px-4">
  <form class="mx-auto w-full max-w-sm" onsubmit={handleSubmit}>
    <img src={palworldLogo} alt="PalWorld Logo" class="mx-auto w-64" />
    <div class="mt-4 grid gap-1">
      <label for="password" class="block text-center text-sm">Enter your password</label>
      <div class="relative">
        <Input
          id="password"
          type={showPassword ? "text" : "password"}
          placeholder="Password"
          class="w-full"
          bind:value={password}
          required
        />
        <button
          type="button"
          class="absolute top-1/2 right-2 -translate-y-1/2 p-1 text-gray-500 focus-visible:ring-2 focus-visible:ring-primary focus-visible:outline-none"
          onclick={() => (showPassword = !showPassword)}
        >
          {#if showPassword}
            <IconEyeOff class="size-5" />
          {:else}
            <IconEye class="size-5" />
          {/if}
        </button>
      </div>
      {#if error}
        <p class="text-sm text-danger">{error}</p>
      {/if}
    </div>
    <Button type="submit" class="mt-4 w-full" loading={pending}>Connect</Button>
  </form>
</div>
