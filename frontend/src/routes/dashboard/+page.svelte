<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { auth } from '$lib/stores/auth';
  import { listRooms, createRoom, type Room } from '$lib/api';

  let rooms = $state<Room[]>([]);
  let newRoomName = $state('');
  let loading = $state(true);
  let error = $state('');

  onMount(async () => {
    if (!auth.getToken()) {
      goto('/');
      return;
    }
    await loadRooms();
  });

  async function loadRooms() {
    loading = true;
    try {
      rooms = await listRooms(auth.getToken()!);
    } catch (err) {
      error = err instanceof Error ? err.message : 'Failed to load';
    } finally {
      loading = false;
    }
  }

  async function create() {
    if (!newRoomName.trim()) return;
    try {
      const room = await createRoom(auth.getToken()!, newRoomName.trim());
      goto(`/room/${room.slug}`);
    } catch (err) {
      error = err instanceof Error ? err.message : 'Failed to create';
    }
  }

  function logout() {
    auth.logout();
    goto('/');
  }
</script>

<main class="mx-auto min-h-screen max-w-3xl p-4">
  <header class="mb-8 flex items-center justify-between">
    <div>
      <h1 class="text-xl font-bold">Your rooms</h1>
      <p class="text-sm text-zinc-400">Create or join a meeting</p>
    </div>
    <button class="btn-ghost text-sm" onclick={logout}>Sign out</button>
  </header>

  <div class="card mb-6 flex gap-2">
    <input class="input" placeholder="Room name" bind:value={newRoomName} />
    <button class="btn-primary shrink-0" onclick={create}>Create</button>
  </div>

  {#if error}
    <p class="mb-4 text-sm text-red-400">{error}</p>
  {/if}

  {#if loading}
    <p class="text-zinc-400">Loading…</p>
  {:else if rooms.length === 0}
    <p class="text-zinc-400">No rooms yet. Create one above.</p>
  {:else}
    <ul class="space-y-2">
      {#each rooms as room}
        <li>
          <a
            href="/room/{room.slug}"
            class="card flex items-center justify-between transition hover:border-callerz-500"
          >
            <span class="font-medium">{room.name}</span>
            <span class="text-xs text-zinc-500">{room.member_count ?? 0} members</span>
          </a>
        </li>
      {/each}
    </ul>
  {/if}
</main>
