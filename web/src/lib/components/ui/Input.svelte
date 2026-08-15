<script lang="ts">
  import { cn, type WithElementRef } from "$lib/utils.js"
  import type { HTMLInputAttributes, HTMLInputTypeAttribute } from "svelte/elements"

  type InputType = Exclude<HTMLInputTypeAttribute, "file">

  type Props = WithElementRef<
    Omit<HTMLInputAttributes, "type"> &
      ({ type: "file"; files?: FileList } | { type?: InputType; files?: undefined })
  >

  let {
    ref = $bindable(null),
    value = $bindable(),
    type,
    files = $bindable(),
    class: className,
    "data-slot": dataSlot = "input",
    ...restProps
  }: Props = $props()
</script>

{#if type === "file"}
  <input
    bind:this={ref}
    data-slot={dataSlot}
    class={cn(
      "border bg-input px-4 py-2 focus-visible:border-ring focus-visible:ring-2 focus-visible:outline-none",
      className,
    )}
    type="file"
    bind:files
    bind:value
    {...restProps}
  />
{:else}
  <input
    bind:this={ref}
    data-slot={dataSlot}
    class={cn(
      "border bg-input px-4 py-2 focus-visible:border-ring focus-visible:ring-2 focus-visible:outline-none",
      className,
    )}
    {type}
    bind:value
    {...restProps}
  />
{/if}
