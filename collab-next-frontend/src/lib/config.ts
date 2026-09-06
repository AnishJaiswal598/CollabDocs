const apiBase = process.env.NEXT_PUBLIC_API_BASE?.trim();
const wsBase = process.env.NEXT_PUBLIC_WS_BASE?.trim();

if (!apiBase || !wsBase) {
  throw new Error("Frontend API configuration is missing");
}

export const API_BASE = apiBase;
export const WS_BASE = wsBase;

export function apiUrl(path: string): string {
  if (!path) return path;
  if (path.startsWith("http://") || path.startsWith("https://")) return path;
  // ensure no double slash
  return `${API_BASE.replace(/\/$/, "")}${path.startsWith("/") ? path : `/${path}`}`;
}
