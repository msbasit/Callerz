export interface User {
  id: string;
  email: string;
  display_name: string;
}

export interface Room {
  id: string;
  slug: string;
  name: string;
  owner_id: string;
  member_count?: number;
  created_at: string;
}

export interface Message {
  id: string;
  user_id: string;
  display_name: string;
  content: string;
  created_at: string;
}

export interface ICEConfig {
  iceTransportPolicy: string;
  iceServers: RTCIceServer[];
}

const API = import.meta.env.VITE_API_URL || '';

function headers(token?: string | null): HeadersInit {
  const h: HeadersInit = { 'Content-Type': 'application/json' };
  if (token) h['Authorization'] = `Bearer ${token}`;
  return h;
}

export async function register(email: string, password: string, displayName: string) {
  const res = await fetch(`${API}/api/v1/auth/register`, {
    method: 'POST',
    headers: headers(),
    body: JSON.stringify({ email, password, display_name: displayName })
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || 'Registration failed');
  return data as { token: string; user: User };
}

export async function login(email: string, password: string) {
  const res = await fetch(`${API}/api/v1/auth/login`, {
    method: 'POST',
    headers: headers(),
    body: JSON.stringify({ email, password })
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || 'Login failed');
  return data as { token: string; user: User };
}

export async function listRooms(token: string) {
  const res = await fetch(`${API}/api/v1/rooms`, { headers: headers(token) });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || 'Failed to load rooms');
  return data.rooms as Room[];
}

export async function createRoom(token: string, name: string) {
  const res = await fetch(`${API}/api/v1/rooms`, {
    method: 'POST',
    headers: headers(token),
    body: JSON.stringify({ name, is_public: false })
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || 'Failed to create room');
  return data as Room;
}

export async function joinRoom(token: string, slug: string) {
  const res = await fetch(`${API}/api/v1/rooms/${slug}/join`, {
    method: 'POST',
    headers: headers(token)
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || 'Failed to join room');
  return data as { room: Room; ice_config: ICEConfig };
}

export async function createInvite(token: string, slug: string) {
  const res = await fetch(`${API}/api/v1/rooms/${slug}/invite`, {
    method: 'POST',
    headers: headers(token),
    body: JSON.stringify({})
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || 'Failed to create invite');
  return data as { token: string; url: string };
}

export async function joinByInvite(token: string, inviteToken: string) {
  const res = await fetch(`${API}/api/v1/rooms/join-invite`, {
    method: 'POST',
    headers: headers(token),
    body: JSON.stringify({ token: inviteToken })
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || 'Invalid invite');
  return data as { room: Room; ice_config: ICEConfig };
}

export async function uploadFile(token: string, slug: string, file: File) {
  const form = new FormData();
  form.append('file', file);
  const res = await fetch(`${API}/api/v1/rooms/${slug}/files`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${token}` },
    body: form
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || 'Upload failed');
  return data;
}

export function wsUrl(room: string, token: string): string {
  const base = import.meta.env.VITE_WS_URL || (typeof window !== 'undefined'
    ? `${window.location.protocol === 'https:' ? 'wss' : 'ws'}://${window.location.host}`
    : 'ws://localhost:8080');
  return `${base}/ws?room=${encodeURIComponent(room)}&token=${encodeURIComponent(token)}`;
}

export function inviteLink(token: string): string {
  return `${window.location.origin}/join/${token}`;
}
