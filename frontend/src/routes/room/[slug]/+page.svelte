<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import { auth } from '$lib/stores/auth';
  import { joinRoom, createInvite, uploadFile, inviteLink, wsUrl, type Message } from '$lib/api';
  import { RoomSocket } from '$lib/ws/socket';
  import { WebRTCClient } from '$lib/webrtc/client';

  let slug = $derived($page.params.slug);
  let roomName = $state('');
  let messages = $state<Message[]>([]);
  let chatInput = $state('');
  let participants = $state<{ user_id: string; display_name: string; status: string }[]>([]);
  let remoteVideos = $state<Map<string, MediaStream>>(new Map());
  let localVideo = $state<HTMLVideoElement | undefined>();
  let error = $state('');
  let inviteUrl = $state('');
  let muted = $state(false);
  let videoOff = $state(false);
  let sharing = $state(false);

  let socket: RoomSocket;
  let webrtc: WebRTCClient;
  let localStream: MediaStream | null = null;
  let userId = $state('');

  onMount(async () => {
    const token = auth.getToken();
    if (!token) {
      goto('/');
      return;
    }
    userId = JSON.parse(localStorage.getItem('callerz_user') || '{}').id;

    try {
      const { room, ice_config } = await joinRoom(token, slug);
      roomName = room.name;

      webrtc = new WebRTCClient();
      webrtc.configure(ice_config);
      webrtc.sendSignal = (type, payload) => socket?.send(type, payload);
      webrtc.onRemoteStream = (uid, stream) => {
        remoteVideos.set(uid, stream);
        remoteVideos = new Map(remoteVideos);
      };
      webrtc.onPeerLeft = (uid) => {
        remoteVideos.delete(uid);
        remoteVideos = new Map(remoteVideos);
      };

      localStream = await webrtc.startLocal();
      if (localVideo) localVideo.srcObject = localStream;

      socket = new RoomSocket();
      socket.connect(wsUrl(slug, token));

      socket.on((msg) => {
        switch (msg.type) {
          case 'chat.history':
            messages = msg.payload as Message[];
            break;
          case 'chat.message':
            messages = [...messages, msg.payload as Message];
            break;
          case 'presence.list':
            participants = msg.payload as typeof participants;
            for (const p of participants) {
              if (p.user_id !== userId) {
                webrtc.connectToPeer(p.user_id, userId, true);
              }
            }
            break;
          case 'presence.update':
            const p = msg.payload as { user_id: string; display_name: string; status: string };
            if (p.status === 'online' && p.user_id !== userId) {
              webrtc.connectToPeer(p.user_id, userId, true);
              if (!participants.find((x) => x.user_id === p.user_id)) {
                participants = [...participants, p];
              }
            } else if (p.status === 'offline') {
              webrtc.removePeer(p.user_id);
              participants = participants.filter((x) => x.user_id !== p.user_id);
            }
            break;
          case 'webrtc.offer':
            const offerPayload = msg.payload as { to: string; sdp: string; from: string };
            if (offerPayload.to === userId) {
              webrtc.handleOffer(offerPayload.from, offerPayload.sdp);
            }
            break;
          case 'webrtc.answer':
            const ansPayload = msg.payload as { to: string; sdp: string; from: string };
            if (ansPayload.to === userId) {
              webrtc.handleAnswer(ansPayload.from, ansPayload.sdp);
            }
            break;
          case 'webrtc.ice':
            const icePayload = msg.payload as {
              to: string;
              candidate: string;
              sdpMid?: string;
              sdpMLineIndex?: number;
              from: string;
            };
            if (icePayload.to === userId) {
              webrtc.handleIce(icePayload.from, icePayload.candidate, icePayload.sdpMid, icePayload.sdpMLineIndex);
            }
            break;
        }
      });
    } catch (err) {
      error = err instanceof Error ? err.message : 'Failed to join room';
    }
  });

  onDestroy(() => {
    socket?.close();
    webrtc?.stopLocal();
  });

  function sendChat(e: Event) {
    e.preventDefault();
    if (!chatInput.trim()) return;
    socket.sendChat(chatInput.trim());
    chatInput = '';
  }

  async function copyInvite() {
    const token = auth.getToken()!;
    const inv = await createInvite(token, slug);
    inviteUrl = inviteLink(inv.token);
    await navigator.clipboard.writeText(inviteUrl);
  }

  function toggleMute() {
    muted = !muted;
    webrtc.toggleMute(!muted);
  }

  function toggleVideo() {
    videoOff = !videoOff;
    webrtc.toggleVideo(!videoOff);
  }

  async function toggleShare() {
    if (sharing) {
      webrtc.stopScreen();
      sharing = false;
    } else {
      await webrtc.startScreen();
      sharing = true;
      socket.send('media.screen', { active: true });
    }
  }

  async function onFileSelect(e: Event) {
    const input = e.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    await uploadFile(auth.getToken()!, slug, file);
    input.value = '';
  }
</script>

<main class="flex h-screen flex-col bg-zinc-950">
  <header class="flex items-center justify-between border-b border-zinc-800 px-4 py-3">
    <div>
      <h1 class="font-semibold">{roomName || slug}</h1>
      <p class="text-xs text-zinc-500">{participants.length + 1} online</p>
    </div>
    <div class="flex gap-2">
      <button class="btn-ghost text-xs" onclick={copyInvite}>Copy invite</button>
      <a href="/dashboard" class="btn-ghost text-xs">Leave</a>
    </div>
  </header>

  {#if error}
    <p class="p-4 text-red-400">{error}</p>
  {:else}
    <div class="flex flex-1 overflow-hidden">
      <!-- Video grid -->
      <section class="flex flex-1 flex-col p-4">
        <div class="grid flex-1 grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-3">
          <div class="relative overflow-hidden rounded-xl bg-zinc-900">
            <video bind:this={localVideo} autoplay playsinline muted class="h-full w-full object-cover"></video>
            <span class="absolute bottom-2 left-2 rounded bg-black/60 px-2 py-0.5 text-xs">You</span>
          </div>
          {#each [...remoteVideos.entries()] as [uid, stream]}
            <div class="relative overflow-hidden rounded-xl bg-zinc-900">
              <video autoplay playsinline class="h-full w-full object-cover" use:videoStream={stream}></video>
              <span class="absolute bottom-2 left-2 rounded bg-black/60 px-2 py-0.5 text-xs">
                {participants.find((p) => p.user_id === uid)?.display_name || 'Guest'}
              </span>
            </div>
          {/each}
        </div>

        <div class="mt-4 flex justify-center gap-2">
          <button class="btn-ghost" onclick={toggleMute}>{muted ? 'Unmute' : 'Mute'}</button>
          <button class="btn-ghost" onclick={toggleVideo}>{videoOff ? 'Camera on' : 'Camera off'}</button>
          <button class="btn-ghost" onclick={toggleShare}>{sharing ? 'Stop share' : 'Share screen'}</button>
          <label class="btn-ghost cursor-pointer">
            Upload
            <input type="file" class="hidden" onchange={onFileSelect} />
          </label>
        </div>
      </section>

      <!-- Chat -->
      <aside class="flex w-80 flex-col border-l border-zinc-800">
        <div class="flex-1 overflow-y-auto p-3 space-y-2">
          {#each messages as msg}
            <div class="text-sm">
              <span class="font-medium text-callerz-500">{msg.display_name}</span>
              <span class="text-zinc-500"> · </span>
              <span class="text-zinc-300">{msg.content}</span>
            </div>
          {/each}
        </div>
        <form class="border-t border-zinc-800 p-3" onsubmit={sendChat}>
          <input class="input" placeholder="Message…" bind:value={chatInput} />
        </form>
      </aside>
    </div>
  {/if}
</main>

<script module lang="ts">
  export function videoStream(node: HTMLVideoElement, stream: MediaStream) {
    node.srcObject = stream;
    return {
      update(s: MediaStream) {
        node.srcObject = s;
      }
    };
  }
</script>