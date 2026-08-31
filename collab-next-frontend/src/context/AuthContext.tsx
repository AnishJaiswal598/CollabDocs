import React, {
  createContext,
  useContext,
  useEffect,
  useState,
  ReactNode,
} from "react";
import { useRouter } from "next/router";
import { setAccessTokenLocal } from "../lib/auth";
import { apiUrl } from "../lib/config";

type User = any;

type AuthContextType = {
  accessToken?: string;
  user?: User;
  loading: boolean;
  login: (email: string, password: string) => Promise<void>;
  signup: (name: string, email: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
  refresh: () => Promise<boolean>;
};

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export const AuthProvider = ({ children }: { children: ReactNode }) => {
  const [accessToken, setAccessToken] = useState<string | undefined>(undefined);
  const [user, setUser] = useState<User | undefined>(undefined);
  const [loading, setLoading] = useState(true);
  const router = useRouter();

  // keep module-level store in sync for apiFetch
  const setAccess = (token?: string) => {
    setAccessToken(token);
    setAccessTokenLocal(token);
  };

  const fetchUser = async (token?: string) => {
    try {
      const headers: Record<string, string> = {};
      if (token) headers["Authorization"] = `Bearer ${token}`;
      const res = await fetch(apiUrl("/auth/user"), {
        method: "GET",
        credentials: "include",
        headers,
      });
      if (!res.ok) {
        setUser(undefined);
        return;
      }
      const data = await res.json();
      // Normalize API response shape: some backends return { user: { ... } }, others return the user object directly.
      setUser(data?.user ?? data);
    } catch (e) {
      setUser(undefined);
    }
  };

  const refresh = async (): Promise<boolean> => {
    try {
      const res = await fetch(apiUrl("/auth/refresh"), {
        method: "POST",
        credentials: "include",
      });
      if (!res.ok) {
        setAccess(undefined);
        setUser(undefined);
        return false;
      }
      const data = await res.json();
      if (data?.access_token) {
        setAccess(data.access_token);
        await fetchUser(data.access_token);
      } else {
        // if server doesn't return access but /auth/user works with cookie, attempt to fetch user
        await fetchUser(undefined);
      }
      return true;
    } catch (e) {
      setAccess(undefined);
      setUser(undefined);
      return false;
    }
  };

  useEffect(() => {
    (async () => {
      await refresh();
      setLoading(false);
    })();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const login = async (email: string, password: string) => {
    const res = await fetch(apiUrl("/auth/login"), {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      credentials: "include",
      body: JSON.stringify({ email, password }),
    });
    if (!res.ok) {
      const text = await res.text().catch(() => "");
      throw new Error(text || "login failed");
    }

    // backend may set refresh cookie and/or return access; call refresh to obtain access token in-memory
    const ok = await refresh();
    if (!ok) throw new Error("silent refresh failed after login");
  };

  const signup = async (name: string, email: string, password: string) => {
    const res = await fetch(apiUrl("/auth/register"), {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      credentials: "include",
      body: JSON.stringify({ name, email, password }),
    });
    if (!res.ok) {
      const text = await res.text().catch(() => "");
      throw new Error(text || "signup failed");
    }

    const ok = await refresh();
    if (!ok) throw new Error("silent refresh failed after signup");
  };

  const logout = async () => {
    try {
      const headers: Record<string, string> = {};
      if (accessToken) headers["Authorization"] = `Bearer ${accessToken}`;
      await fetch(apiUrl("/auth/logout"), {
        method: "POST",
        credentials: "include",
        headers,
      });
    } catch (e) {
      // ignore
    }
    setAccess(undefined);
    setUser(undefined);
    if (typeof window !== "undefined") router.push("/login");
  };

  return (
    <AuthContext.Provider
      value={{ accessToken, user, loading, login, signup, logout, refresh }}
    >
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used within AuthProvider");
  return ctx;
};
