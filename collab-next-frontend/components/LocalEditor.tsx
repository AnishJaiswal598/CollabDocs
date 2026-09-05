import { useEffect, useRef, useState } from "react";
import { EditorContent, useEditor } from "@tiptap/react";
import StarterKit from "@tiptap/starter-kit";
import Underline from "@tiptap/extension-underline";
import Collaboration from "@tiptap/extension-collaboration";
import * as Y from "yjs";
import styles from "./LocalEditor.module.css";
import { base64ToUint8Array, uint8ArrayToBase64 } from "../lib/base64";

type LocalEditorProps = {
  docId: string;
};

export default function LocalEditor({ docId }: LocalEditorProps) {
  const [ydoc] = useState(() => new Y.Doc());
  const socketRef = useRef<WebSocket | null>(null);

  const editor = useEditor({
    immediatelyRender: false,
    extensions: [
      StarterKit.configure({
        undoRedo: false,
      }),
      Underline,
      Collaboration.configure({
        document: ydoc,
        field: "default",
      }),
    ],
    editorProps: {
      attributes: {
        class: styles.editorArea,
        "data-placeholder": "Start writing...",
        "aria-label": "Document editor",
      },
    },
  });

  useEffect(() => {
    const handleDocUpdate = (update: Uint8Array, origin: unknown) => {
      if (origin === "remote-origin") return;

      const socket = socketRef.current;
      if (socket?.readyState === WebSocket.OPEN) {
        socket.send(uint8ArrayToBase64(update));
      }
    };

    ydoc.on("update", handleDocUpdate);
    return () => {
      ydoc.off("update", handleDocUpdate);
      ydoc.destroy();
    };
  }, [ydoc]);

  useEffect(() => {
    const wsBase = (
      process.env.NEXT_PUBLIC_WS_BASE ||
      `${process.env.NEXT_PUBLIC_API_BASE || "http://localhost:8080"}`
    ).replace(/^http/, "ws");
    const socket = new WebSocket(`${wsBase}/ws?doc=${docId}`);
    socketRef.current = socket;

    socket.onclose = () => {
      if (socketRef.current === socket) {
        socketRef.current = null;
      }
    };
    socket.onmessage = (event) => {
      try {
        Y.applyUpdate(ydoc, base64ToUint8Array(event.data as string), "remote-origin");
      } catch (error) {
        console.error("[ws] applyUpdate failed:", error);
      }
    };

    return () => {
      socket.close();
      if (socketRef.current === socket) {
        socketRef.current = null;
      }
    };
  }, [docId, ydoc]);

  return (
    <div className={styles.editorWrap}>
      <div className={styles.toolbar} role="toolbar" aria-label="Text formatting">
        <button
          type="button"
          className={`${styles.toolbarButton} ${
            editor?.isActive("bold") ? styles.active : ""
          }`}
          onClick={() => editor?.chain().focus().toggleBold().run()}
          aria-label="Bold"
          aria-pressed={editor?.isActive("bold") ?? false}
        >
          <strong>B</strong>
        </button>
        <button
          type="button"
          className={`${styles.toolbarButton} ${
            editor?.isActive("italic") ? styles.active : ""
          }`}
          onClick={() => editor?.chain().focus().toggleItalic().run()}
          aria-label="Italic"
          aria-pressed={editor?.isActive("italic") ?? false}
        >
          <em>I</em>
        </button>
        <button
          type="button"
          className={`${styles.toolbarButton} ${
            editor?.isActive("underline") ? styles.active : ""
          }`}
          onClick={() => editor?.chain().focus().toggleUnderline().run()}
          aria-label="Underline"
          aria-pressed={editor?.isActive("underline") ?? false}
        >
          <u>U</u>
        </button>
      </div>
      <EditorContent editor={editor} />
    </div>
  );
}
