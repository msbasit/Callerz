import { writable, get } from 'svelte/store';
import type { User } from '$lib/api';

const TOKEN_KEY = 'callerz_token';
const USER_KEY = 'callerz_user';

function createAuthStore() {
  const token = writable<string | null>(null);
  const user = writable<User | null>(null);

  return {
    subscribe: user.subscribe,
    token,
    init() {
      const t = localStorage.getItem(TOKEN_KEY);
      const u = localStorage.getItem(USER_KEY);
      if (t && u) {
        token.set(t);
        user.set(JSON.parse(u));
      }
    },
    setSession(t: string, u: User) {
      localStorage.setItem(TOKEN_KEY, t);
      localStorage.setItem(USER_KEY, JSON.stringify(u));
      token.set(t);
      user.set(u);
    },
    logout() {
      localStorage.removeItem(TOKEN_KEY);
      localStorage.removeItem(USER_KEY);
      token.set(null);
      user.set(null);
    },
    getToken() {
      return get(token);
    }
  };
}

export const auth = createAuthStore();
