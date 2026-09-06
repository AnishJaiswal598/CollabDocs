function requiredPublicEnv(name: "NEXT_PUBLIC_API_BASE" | "NEXT_PUBLIC_WS_BASE"): string {
  const value = process.env[name]?.trim();
  if (!value) {
    throw new Error(`${name} must be configured before building the frontend`);
  }
  return value;
}

export const API_BASE = requiredPublicEnv("NEXT_PUBLIC_API_BASE");
export const WS_BASE = requiredPublicEnv("NEXT_PUBLIC_WS_BASE");

export function apiUrl(path: string): string {
  if (!path) return path;
  if (path.startsWith("http://") || path.startsWith("https://")) return path;
  // ensure no double slash
  return `${API_BASE.replace(/\/$/, "")}${path.startsWith("/") ? path : `/${path}`}`;
}
