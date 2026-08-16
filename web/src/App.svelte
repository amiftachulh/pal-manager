<script>
  import "./app.css"
  import { onMount } from "svelte"
  import Login from "$lib/components/Login.svelte"
  import { initAuth, auth } from "$lib/auth.svelte"
  import Dashboard from "$lib/components/Dashboard.svelte"
  import { Toaster } from "svelte-sonner"

  onMount(() => {
    initAuth()
  })
</script>

{#if auth.isLoading}
  <div></div>
{:else if auth.isAuthenticated}
  <Dashboard />
{:else}
  <Login />
{/if}

<Toaster
  toastOptions={{
    unstyled: true,
    classes: {
      toast:
        "group flex items-center gap-3 w-full rounded-none border border border-primary bg-card px-4 py-3",
      title: "text-foreground text-sm font-medium tracking-wide",
      description: "text-foreground text-xs mt-0.5 opacity-80",
      actionButton:
        "rounded-none border border-primary bg-transparent text-primary text-xs font-bold px-3 py-1 hover:bg-primary hover:text-primary-foreground transition-none",
      cancelButton:
        "rounded-none border border-border bg-transparent text-foreground text-xs px-3 py-1 opacity-70",
      closeButton: "rounded-none border border-border bg-card text-foreground",
      warning: "border-warning!",
      error: "border-danger!",
    },
  }}
/>
