<script lang="ts">
  import palworldLogo from "$assets/palworld.webp"
  import { onMount } from "svelte"
  import { auth, logout } from "$lib/auth.svelte"
  import { toast } from "svelte-sonner"
  import Button from "./ui/Button.svelte"
  import IconPlayerPlay from "./icons/IconPlayerPlay.svelte"
  import IconPlayerStop from "./icons/IconPlayerStop.svelte"
  import { privateApi } from "$lib/api"
  import Spinner from "./ui/Spinner.svelte"
  import IconGauge from "./icons/IconGauge.svelte"
  import IconUsers from "./icons/IconUsers.svelte"
  import IconTent from "./icons/IconTent.svelte"
  import IconSun from "./icons/IconSun.svelte"
  import IconLogout from "./icons/IconLogout.svelte"

  interface ServerStatus {
    state: "loading" | "offline" | "starting" | "online" | "stopping"
    metrics: {
      serverfps: number
      currentplayernum: number
      serverframetime: number
      maxplayernum: number
      uptime: number
      basecampnum: number
      days: number
    } | null
  }

  let server = $state<ServerStatus>({ state: "loading", metrics: null })

  async function handleClick() {
    if (server.state === "offline") {
      server.state = "starting"
      const res = await privateApi("/api/server/start", {
        method: "POST",
      })
      if (!res.ok) {
        if (res.status !== 401) {
          toast.error("Failed to start server")
        }
        server.state = "offline"
      }
    } else if (server.state === "online") {
      server.state = "stopping"
      const res = await privateApi("/api/server/stop", {
        method: "POST",
      })
      if (!res.ok) {
        if (res.status !== 401) {
          toast.error("Failed to stop server")
        }
        server.state = "online"
      }
    }
  }

  onMount(() => {
    let sessionExpired = false
    const eventSource = new EventSource(`/api/server/events?token=${auth.token}`)

    eventSource.addEventListener("message", (e) => {
      const data = JSON.parse(e.data)
      server = data
    })

    eventSource.addEventListener("close", () => {
      sessionExpired = true
      logout()
      toast.warning("Session expired. Please log in again.")
      eventSource.close()
    })

    eventSource.addEventListener("error", () => {
      if (sessionExpired || eventSource.readyState === eventSource.CLOSED) {
        eventSource.close()
        return
      }

      toast.error("Error connecting to server")
      server = {
        state: "offline",
        metrics: null,
      }
    })

    return () => {
      eventSource.close()
    }
  })
</script>

<div class="relative min-h-svh p-4 pt-16 sm:pt-4">
  <Button onclick={logout} class="absolute top-4 right-4 px-3 py-1 text-sm">
    <IconLogout />
    Logout
  </Button>

  <div class="mx-auto flex w-full max-w-sm flex-col items-center gap-4">
    <img src={palworldLogo} alt="PalWorld Logo" class="mx-auto w-64" />

    {#if server.state === "loading"}
      <p class="animate-pulse">Checking server status...</p>
    {:else}
      <div class="flex w-full flex-col items-center gap-2">
        <Button
          class="w-full"
          disabled={server.state === "starting" || server.state === "stopping"}
          onclick={handleClick}
        >
          {#if server.state === "offline"}
            <IconPlayerPlay />
            Start
          {:else if server.state === "starting"}
            <Spinner />
            Starting
          {:else if server.state === "online"}
            <IconPlayerStop />
            Stop
          {:else if server.state === "stopping"}
            <Spinner />
            Stopping
          {/if}
        </Button>
        <p class="text-sm">{server.state === "online" ? "Online" : "Offline"}</p>

        {#if server.metrics}
          <div class="grid grid-cols-2 gap-4">
            <div class="flex items-center gap-3 rounded-lg p-4">
              <IconGauge class="size-6 text-emerald-600 dark:text-emerald-500" />
              <div>
                <p class="text-muted-foreground text-xs">FPS</p>
                <p class="text-lg font-bold">{server.metrics.serverfps}</p>
              </div>
            </div>
            <div class="flex items-center gap-3 rounded-lg p-4">
              <IconUsers class="size-6 text-blue-600 dark:text-blue-500" />
              <div>
                <p class="text-muted-foreground text-xs">Players</p>
                <p class="text-lg font-bold">
                  {server.metrics.currentplayernum} / {server.metrics.maxplayernum}
                </p>
              </div>
            </div>
            <div class="flex items-center gap-3 rounded-lg p-4">
              <IconTent class="size-6 text-amber-600 dark:text-amber-500" />
              <div>
                <p class="text-muted-foreground text-xs">Base Camps</p>
                <p class="text-lg font-bold">{server.metrics.basecampnum}</p>
              </div>
            </div>
            <div class="flex items-center gap-3 rounded-lg p-4">
              <IconSun class="size-6 text-yellow-600 dark:text-yellow-500" />
              <div>
                <p class="text-muted-foreground text-xs">In-Game Days</p>
                <p class="text-lg font-bold">{server.metrics.days}</p>
              </div>
            </div>
          </div>
        {/if}
      </div>
    {/if}
  </div>
</div>
