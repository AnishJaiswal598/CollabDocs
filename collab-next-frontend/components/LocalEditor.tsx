import { useEffect, useRef, useState } from "react";
import styles from "./LocalEditor.module.css";
import * as Y from "yjs";
import { base64ToUint8Array, uint8ArrayToBase64 } from "../lib/base64";

type LocalEditorProps = {
  docId: string;
};

export default function LocalEditor({ docId }: LocalEditorProps) {
  const docRef = useRef<Y.Doc | null>(null);
  const textRef = useRef<Y.Text | null>(null);
  const [content, setContent] = useState("");

  useEffect(() => {
    const doc = new Y.Doc();
    const text = doc.getText("content");
    docRef.current = doc;
    textRef.current = text;

    const syncFromYText = () => {
      setContent(text.toString());
    };

    text.observe(syncFromYText);
    syncFromYText();

    return () => {
      text.unobserve(syncFromYText);
      doc.destroy();
      docRef.current = null;
      textRef.current = null;
    };
  }, []);

  useEffect(() => {
    const WS_BASE = (
      process.env.NEXT_PUBLIC_WS_BASE ||
      `${process.env.NEXT_PUBLIC_API_BASE || "http://localhost:8080"}`
    ).replace(/^http/, "ws");
    const socket = new WebSocket(`${WS_BASE}/ws?doc=${docId}`);
    const doc = docRef.current;

    const handleDocUpdate = (update: Uint8Array, origin: unknown) => {
      if (origin === "remote-origin") return;
      const encoded = uint8ArrayToBase64(update);
      if (socket.readyState === WebSocket.OPEN) {
        socket.send(encoded);
      }
    };

    if (doc) {
      doc.on("update", handleDocUpdate);
    }

    socket.onmessage = (event) => {
      const doc = docRef.current;
      if (!doc) return;
      try {
        const decoded = base64ToUint8Array(event.data as string);
        Y.applyUpdate(doc, decoded, "remote-origin");
      } catch (error) {
        console.error("[ws] applyUpdate failed:", error);
      }
    };

    return () => {
      if (doc) {
        doc.off("update", handleDocUpdate);
      }
      socket.close();
    };
  }, [docId]);

  const handleChange = (event: React.ChangeEvent<HTMLTextAreaElement>) => {
    const text = textRef.current;
    if (!text) return;

    const nextValue = event.target.value;
    const currentValue = text.toString();

    if (currentValue === nextValue) {
      return;
    }

    let start = 0;
    const maxPrefix = Math.min(currentValue.length, nextValue.length);
    while (start < maxPrefix && currentValue[start] === nextValue[start]) {
      start += 1;
    }

    let currentEnd = currentValue.length;
    let nextEnd = nextValue.length;
    while (
      currentEnd > start &&
      nextEnd > start &&
      currentValue[currentEnd - 1] === nextValue[nextEnd - 1]
    ) {
      currentEnd -= 1;
      nextEnd -= 1;
    }

    const removedLength = currentEnd - start;
    const insertedText = nextValue.slice(start, nextEnd);

    if (removedLength > 0) {
      text.delete(start, removedLength);
    }

    if (insertedText.length > 0) {
      text.insert(start, insertedText);
    }
  };

  return (
    <div className={styles.editorWrap}>
      <textarea
        className={styles.editorArea}
        value={content}
        onChange={handleChange}
        placeholder="Start writing…"
      />
    </div>
  );
}
