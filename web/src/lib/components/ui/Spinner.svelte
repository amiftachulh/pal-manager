<script lang="ts">
  import { cn } from "$lib/utils"
  import type { ComponentProps } from "svelte"
  import IconLoader from "../icons/IconLoader.svelte"

  const { class: className, ...props }: ComponentProps<typeof IconLoader> = $props()
</script>

<IconLoader class={cn("animate-spin", className)} {...props} />
