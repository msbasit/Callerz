<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { auth } from '$lib/stores/auth';
  import { login, register } from '$lib/api';

  let mode = $state<'login' | 'register'>('login');
  let email = $state('');
  let password = $state('');
  let displayName = $state('');
  let error = $state('');
  let loading = $state(false);

  onMount(() => {
    auth.init();
    if (auth.getToken()) goto('/dashboard');
  });

  async function submit(e: Event) {
    e.preventDefault();
    error = '';
    loading = true;
    try {
      const result =
        mode === 'login'
          ? await login(email, password)
          : await register(email, password, displayName);
      auth.setSession(result.token, result.user);
      goto('/dashboard');
    } catch (err) {
      error = err instanceof Error ? err.message : 'Something went wrong';
    } finally {
      loading = false;
    }
  }
</script>

<main class="flex min-h-screen items-center justify-center p-4">
  <div class="card w-full max-w-md space-y-6">
    <div class="text-center">
      <h1 class="text-2xl font-bold tracking-tight">Callerz</h1>
      <p class="mt-1 text-sm text-zinc-400">Free self-hosted calls & chat</p>
    </div>

    <div class="flex rounded-lg bg-zinc-800 p-1">
      <button
        class="flex-1 rounded-md py-1.5 text-sm {mode === 'login' ? 'bg-zinc-700' : ''}"
        onclick={() => (mode = 'login')}>Sign in</button
      >
      <button
        class="flex-1 rounded-md py-1.5 text-sm {mode === 'register' ? 'bg-zinc-700' : ''}"
        onclick={() => (mode = 'register')}>Register</button
      >
    </div>

    <form class="space-y-4" onsubmit={submit}>
      {#if mode === 'register'}
        <input class="input" placeholder="Display name" bind:value={displayName} required />
      {/if}
      <input class="input" type="email" placeholder="Email" bind:value={email} required />
      <input class="input" type="password" placeholder="Password" bind:value={password} required minlength="8" />

      {#if error}
        <p class="text-sm text-red-400">{error}</p>
      {/if}

      <button class="btn-primary w-full" type="submit" disabled={loading}>
        {loading ? 'Please wait…' : mode === 'login' ? 'Sign in' : 'Create account'}
      </button>
    </form>
  </div>
</main>
