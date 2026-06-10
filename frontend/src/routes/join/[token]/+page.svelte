<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import { auth } from '$lib/stores/auth';
  import { joinByInvite } from '$lib/api';

  let token = $derived($page.params.token);
  let error = $state('');
  let loading = $state(true);

  onMount(async () => {
    const authToken = auth.getToken();
    if (!authToken) {
      goto(`/?invite=${token}`);
      return;
    }
    try {
      const { room } = await joinByInvite(authToken, token);
      goto(`/room/${room.slug}`);
    } catch (err) {
      error = err instanceof Error ? err.message : 'Invalid invite';
      loading = false;
    }
  });
</script>

<main class="flex min-h-screen items-center justify-center">
  {#if loading && !error}
    <p class="text-zinc-400">Joining room…</p>
  {:else if error}
    <p class="text-red-400">{error}</p>
  {/if}
</main>
