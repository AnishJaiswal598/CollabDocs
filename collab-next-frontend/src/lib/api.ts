import { accessToken, setAccessTokenLocal } from "./auth";
import { apiUrl } from "./config";

// apiFetch: attaches Authorization header from in-memory accessToken and always uses credentials: 'include'.
// On 401 it attempts a single POST /auth/refresh (credentials: 'include') to obtain a new access token, updates the in-memory token, and retries the original request once.

function buildInput(input: RequestInfo): RequestInfo {
  if (typeof input === "string") {
    return apiUrl(input);
  }
  return input;
}

export default async function apiFetch(input: RequestInfo, init: RequestInit = {}, refreshAttempted = false): Promise<Response> {
  const resolvedInput = buildInput(input);
  const headers = new Headers(init.headers || {});
  if (accessToken) {
    headers.set("Authorization", `Bearer ${accessToken}`);
  }

  // ensure credentials include
  const res = await fetch(resolvedInput, { ...init, headers, credentials: "include" });

  if (res.status !== 401) {
    return res;
  }

  if (refreshAttempted) {
    return res;
  }

  // try refresh
  try {
    const r = await fetch(apiUrl("/auth/refresh"), { method: "POST", credentials: "include" });
    if (!r.ok) {
      // clear token and redirect to login
      setAccessTokenLocal(undefined);
      if (typeof window !== "undefined") {
        window.location.href = "/login";
      }
      return res;
    }
    const data = await r.json();
    if (data?.access) {
      setAccessTokenLocal(data.access);
    }

    // retry original request with new token
    const headers2 = new Headers(init.headers || {});
    if (data?.access) headers2.set("Authorization", `Bearer ${data.access}`);
    const res2 = await fetch(resolvedInput, { ...init, headers: headers2, credentials: "include" });
    return res2;
  } catch (e) {
    setAccessTokenLocal(undefined);
    if (typeof window !== "undefined") {
      window.location.href = "/login";
    }
    return res;
  }
}
