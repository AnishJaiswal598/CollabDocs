// Simple in-memory token store used by apiFetch and AuthProvider
export let accessToken: string | undefined = undefined;

export function setAccessTokenLocal(token?: string) {
  accessToken = token;
}
