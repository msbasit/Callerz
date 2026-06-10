<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { auth, type User } from '$lib/stores/auth';

  let { children } = $props();
  let ready = $state(false);

  onMount(() => {
    auth.init();
    ready = true;
  });
</script>

{#if ready}
  {@render children()}
{:else}
  <div class="flex min-h-screen items-center justify-center">
    <div class="h-8 w-8 animate-spin rounded-full border-2 border-callerz-500 border-t-transparent"></div>
  </div>
{/if}
