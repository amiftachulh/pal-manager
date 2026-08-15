<script lang="ts">
  import { cn } from "$lib/utils"
  import type { HTMLButtonAttributes } from "svelte/elements"
  import Spinner from "./Spinner.svelte"

  interface ButtonProps extends HTMLButtonAttributes {
    loading?: boolean
  }

  const { class: className, children, disabled, loading, ...props }: ButtonProps = $props()
</script>

<button
  class={cn(
    "group relative inline-flex shrink-0 items-center justify-center gap-2 bg-card px-4 py-2 font-medium whitespace-nowrap hover:bg-primary focus-visible:bg-primary focus-visible:outline-none disabled:pointer-events-none disabled:opacity-50",
    className,
  )}
  disabled={disabled || loading}
  aria-busy={loading}
  {...props}
>
  {#if loading}
    <span class="invisible contents" aria-hidden="true">
      {@render children?.()}
    </span>
    <span class="sr-only">
      {@render children?.()}
    </span>
    <span class="absolute inset-0 flex items-center justify-center">
      <Spinner />
    </span>
  {:else}
    {@render children?.()}
  {/if}

  <!-- top left -->
  <span
    class="absolute -top-1 -left-1 size-2 border-3 border-r-0 border-b-0 border-primary opacity-0
    transition-opacity duration-200
    group-hover:animate-[corner-pulse-tl_1s_ease-in-out_infinite] group-hover:opacity-100
    group-focus-visible:animate-[corner-pulse-tl_1s_ease-in-out_infinite]
    group-focus-visible:opacity-100"
  ></span>

  <!-- top-right -->
  <span
    class="absolute -top-1 -right-1 size-2 border-3 border-b-0 border-l-0 border-primary opacity-0
    transition-opacity duration-200
    group-hover:animate-[corner-pulse-tr_1s_ease-in-out_infinite] group-hover:opacity-100
    group-focus-visible:animate-[corner-pulse-tr_1s_ease-in-out_infinite]
    group-focus-visible:opacity-100"
  ></span>

  <!-- bottom-left -->
  <span
    class="absolute -bottom-1 -left-1 size-2 border-3 border-t-0 border-r-0 border-primary opacity-0
    transition-opacity duration-200
    group-hover:animate-[corner-pulse-bl_1s_ease-in-out_infinite] group-hover:opacity-100
    group-focus-visible:animate-[corner-pulse-bl_1s_ease-in-out_infinite]
    group-focus-visible:opacity-100"
  ></span>

  <!-- bottom-right -->
  <span
    class="absolute -right-1 -bottom-1 size-2 border-3 border-t-0 border-l-0 border-primary opacity-0
    transition-opacity duration-200
    group-hover:animate-[corner-pulse-br_1s_ease-in-out_infinite] group-hover:opacity-100
    group-focus-visible:animate-[corner-pulse-br_1s_ease-in-out_infinite]
    group-focus-visible:opacity-100"
  ></span>
</button>
