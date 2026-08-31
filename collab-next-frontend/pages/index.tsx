import { useState, useEffect } from "react";
import { useRouter } from "next/router";
import Layout from "../components/Layout";
import NoDocuments from "../components/NoDocuments";
import Documents from "../components/Documents";
import CreateRoomModal from "../components/CreateRoomModal";
import { useAuth } from "../src/context/AuthContext";
import type { DocumentItem } from "../types/document";
import apiFetch from "../src/lib/api";

function slugifyTitle(title: string) {
  return title
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "") || "untitled";
}

export default function HomePage() {
  const router = useRouter();
  const auth = useAuth();
  const isLoggedIn = Boolean(auth?.accessToken || auth?.user);
  const [documents, setDocuments] = useState<DocumentItem[]>([]);
  const [isCreateModalOpen, setIsCreateModalOpen] = useState(false);

  const handleNewDocument = () => {
    setIsCreateModalOpen(true);
  };

  const handleOpenDocument = (docId: string, title?: string) => {
    if (!docId) return;
    const slug = title ? `/${slugifyTitle(title)}` : "";
    router.push(`/doc/${docId}${slug}`);
  };

  const handleCreateRoom = async (title: string) => {
    const trimmedTitle = title.trim();
    if (!trimmedTitle) {
      return;
    }

    if (auth.loading) {
      throw new Error("Please wait while your session is loading.");
    }

    if (!auth.accessToken) {
      throw new Error("You are not authenticated. Please log in again.");
    }

    const headers: Record<string, string> = {
      "Content-Type": "application/json",
      Authorization: `Bearer ${auth.accessToken}`,
    };

    const res = await apiFetch("/createRoom", {
      method: "POST",
      headers,
      body: JSON.stringify({ title: trimmedTitle }),
    });

    if (!res.ok) {
      throw new Error("Could not create room");
    }

    const room = await res.json();
    const normalizedRoom: DocumentItem = {
      id: String(room.id ?? ""),
      title: String(room.title ?? trimmedTitle),
      subtitle: "No description",
      lastEdited: "Just now",
      privacy: "Private",
      avatars: ["ME"],
    };

    if (!normalizedRoom.id) {
      throw new Error("Room id missing in response");
    }

    setDocuments((current) => {
      const alreadyExists = current.some((doc) => doc.id === normalizedRoom.id);
      if (alreadyExists) {
        return current;
      }
      return [normalizedRoom, ...current];
    });
    setIsCreateModalOpen(false);
  };

  useEffect(() => {
    let mounted = true;

    const DEFAULT_SUBTITLE = "No description";
    const DEFAULT_LAST_EDITED = "Just now";
    const DEFAULT_PRIVACY: DocumentItem["privacy"] = "Private";
    const DEFAULT_AVATARS = ["ME"];

    const fetchDocs = async () => {
      if (auth.loading) {
        if (mounted) setDocuments([]);
        return;
      }

      if (!isLoggedIn) {
        if (mounted) setDocuments([]);
        return;
      }

      try {
        const headers: Record<string, string> = {};
        if (auth?.accessToken) headers["Authorization"] = "Bearer " + auth.accessToken;

        const res = await apiFetch("/me/docs", { headers });
        if (!res.ok) {
          // leave documents empty on error (maintains existing "no documents" UI)
          if (mounted) setDocuments([]);
          return;
        }

        const data = await res.json();
        const items = Array.isArray(data) ? data : [];
        const mapped = items.map((d: any) => ({
          id: String(d.id ?? d._id ?? ""),
          title: String(d.title ?? "Untitled"),
          subtitle: DEFAULT_SUBTITLE,
          lastEdited: DEFAULT_LAST_EDITED,
          privacy: DEFAULT_PRIVACY,
          avatars: DEFAULT_AVATARS,
        }));

        if (mounted) setDocuments(mapped);
      } catch (e) {
        if (mounted) setDocuments([]);
      }
    };

    fetchDocs();

    return () => {
      mounted = false;
    };
  }, [isLoggedIn, auth, auth.loading]);

  const handleQuickAuth = (action: "login" | "signup") => {
    if (action === "login") {
      router.push("/login");
      return;
    }

    router.push("/signup");
  };

  return (
    <Layout>
      {!isLoggedIn ? (
        // Guest landing: centered vertically with a single login CTA.
        <section
          style={{
            minHeight: "calc(100vh - 160px)",
            display: "flex",
            flexDirection: "column",
            justifyContent: "center",
            alignItems: "center",
            textAlign: "center",
            padding: "2rem 0",
          }}
        >
          <h2 style={{ fontSize: "1.75rem", marginBottom: "0.5rem" }}>
            Welcome to CollabDoc
          </h2>
          <p style={{ color: "rgba(203,213,225,0.7)", marginBottom: "1.5rem" }}>
            Sign in to access your documents and join collaboration rooms.
          </p>
          <div>
            <button
              type="button"
              onClick={() => handleQuickAuth("login")}
              style={{
                padding: "0.6rem 1rem",
                borderRadius: "0.6rem",
                background: "#2563eb",
                color: "#fff",
                border: "1px solid rgba(37,99,235,0.9)",
                boxShadow: "0 6px 18px rgba(37,99,235,0.14)",
                fontWeight: 600,
              }}
            >
              Log In
            </button>
          </div>
        </section>
      ) : documents.length === 0 ? (
        <NoDocuments onCreate={handleNewDocument} />
      ) : (
        <Documents
          documents={documents}
          onCreate={handleNewDocument}
          onOpenDocument={handleOpenDocument}
        />
      )}

      {isCreateModalOpen ? (
        <CreateRoomModal
          onClose={() => setIsCreateModalOpen(false)}
          onCreate={handleCreateRoom}
        />
      ) : null}
    </Layout>
  );
}
