import React, { useEffect, useState } from "react";
import { useRouter } from "next/router";
import apiFetch from "../src/lib/api";
import { useAuth } from "../src/context/AuthContext";

export default function ProtectedPage() {
  const router = useRouter();
  const { loading, user } = useAuth();
  const [data, setData] = useState<any>(null);

  useEffect(() => {
    if (!loading && !user) {
      router.replace("/login");
      return;
    }

    let mounted = true;
    (async () => {
      try {
        const res = await apiFetch("/auth/user");
        if (!res.ok) throw new Error("not authorized");
        const d = await res.json();
        if (mounted) setData(d);
      } catch (e) {
        router.replace("/login");
      }
    })();

    return () => {
      mounted = false;
    };
  }, [loading, user, router]);

  if (loading) return <div>Loading...</div>;

  return (
    <div style={{ padding: "2rem" }}>
      <h1>Protected Page</h1>
      <pre>{JSON.stringify(data || user, null, 2)}</pre>
    </div>
  );
}
