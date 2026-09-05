import { useEffect, useRef, useState } from "react";
import { EditorContent, useEditor } from "@tiptap/react";
import StarterKit from "@tiptap/starter-kit";
import Underline from "@tiptap/extension-underline";
import Collaboration from "@tiptap/extension-collaboration";
import Link from "@tiptap/extension-link";
import TextAlign from "@tiptap/extension-text-align";
import Highlight from "@tiptap/extension-highlight";
import { TextStyle } from "@tiptap/extension-text-style";
import Color from "@tiptap/extension-color";
import Image from "@tiptap/extension-image";
import { Table } from "@tiptap/extension-table";
import TableCell from "@tiptap/extension-table-cell";
import TableHeader from "@tiptap/extension-table-header";
import TableRow from "@tiptap/extension-table-row";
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
      StarterKit,
      Underline,
      Link.configure({ openOnClick: false }),
      TextAlign.configure({ types: ["heading", "paragraph"] }),
      TextStyle,
      Color,
      Highlight,
      Image,
      Table,
      TableRow,
      TableHeader,
      TableCell,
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

  const addLink = () => {
    if (!editor) return;
    const url = window.prompt("Enter a URL");
    if (url) editor.chain().focus().setLink({ href: url }).run();
  };

  const addImage = () => {
    if (!editor) return;
    const url = window.prompt("Enter an image URL");
    if (url) editor.chain().focus().setImage({ src: url, alt: "Document image" }).run();
  };

  return (
    <div className={styles.editorWrap}>
      <div className={styles.toolbar} role="toolbar" aria-label="Text formatting">
        <select
          className={styles.toolbarSelect}
          value={
            editor?.isActive("heading", { level: 1 })
              ? "h1"
              : editor?.isActive("heading", { level: 2 })
                ? "h2"
                : editor?.isActive("heading", { level: 3 })
                  ? "h3"
                  : "p"
          }
          onChange={(event) => {
            if (!editor) return;
            const value = event.target.value;
            if (value === "p") editor.chain().focus().setParagraph().run();
            else editor.chain().focus().toggleHeading({ level: Number(value.slice(1)) as 1 | 2 | 3 }).run();
          }}
          aria-label="Text style"
        >
          <option value="p">Paragraph</option>
          <option value="h1">Heading 1</option>
          <option value="h2">Heading 2</option>
          <option value="h3">Heading 3</option>
        </select>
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
        <button type="button" title="Strikethrough" className={`${styles.toolbarButton} ${editor?.isActive("strike") ? styles.active : ""}`} onClick={() => editor?.chain().focus().toggleStrike().run()} aria-label="Strikethrough" aria-pressed={editor?.isActive("strike") ?? false}>
          <s>S</s>
        </button>
        <button type="button" title="Inline code" className={`${styles.toolbarButton} ${editor?.isActive("code") ? styles.active : ""}`} onClick={() => editor?.chain().focus().toggleCode().run()} aria-label="Inline code" aria-pressed={editor?.isActive("code") ?? false}>
          {"</>"}
        </button>
        <button type="button" title="Highlight" className={`${styles.toolbarButton} ${editor?.isActive("highlight") ? styles.active : ""}`} onClick={() => editor?.chain().focus().toggleHighlight().run()} aria-label="Highlight" aria-pressed={editor?.isActive("highlight") ?? false}>
          H
        </button>
        <label className={styles.colorControl} aria-label="Text color">
          A
          <input type="color" onChange={(event) => editor?.chain().focus().setColor(event.target.value).run()} />
        </label>
        <button type="button" title="Bullet list" className={`${styles.toolbarButton} ${editor?.isActive("bulletList") ? styles.active : ""}`} onClick={() => editor?.chain().focus().toggleBulletList().run()} aria-label="Bullet list" aria-pressed={editor?.isActive("bulletList") ?? false}>
          • List
        </button>
        <button type="button" title="Numbered list" className={`${styles.toolbarButton} ${editor?.isActive("orderedList") ? styles.active : ""}`} onClick={() => editor?.chain().focus().toggleOrderedList().run()} aria-label="Numbered list" aria-pressed={editor?.isActive("orderedList") ?? false}>
          1. List
        </button>
        <button type="button" title="Blockquote" className={`${styles.toolbarButton} ${editor?.isActive("blockquote") ? styles.active : ""}`} onClick={() => editor?.chain().focus().toggleBlockquote().run()} aria-label="Blockquote" aria-pressed={editor?.isActive("blockquote") ?? false}>
          Quote
        </button>
        <button type="button" className={styles.toolbarButton} onClick={() => editor?.chain().focus().setHorizontalRule().run()} aria-label="Horizontal rule">
          Rule
        </button>
        <button type="button" title="Align left" className={`${styles.toolbarButton} ${editor?.isActive({ textAlign: "left" }) ? styles.active : ""}`} onClick={() => editor?.chain().focus().setTextAlign("left").run()} aria-label="Align left" aria-pressed={editor?.isActive({ textAlign: "left" }) ?? false}>
          Left
        </button>
        <button type="button" title="Align center" className={`${styles.toolbarButton} ${editor?.isActive({ textAlign: "center" }) ? styles.active : ""}`} onClick={() => editor?.chain().focus().setTextAlign("center").run()} aria-label="Align center" aria-pressed={editor?.isActive({ textAlign: "center" }) ?? false}>
          Center
        </button>
        <button type="button" title="Align right" className={`${styles.toolbarButton} ${editor?.isActive({ textAlign: "right" }) ? styles.active : ""}`} onClick={() => editor?.chain().focus().setTextAlign("right").run()} aria-label="Align right" aria-pressed={editor?.isActive({ textAlign: "right" }) ?? false}>
          Right
        </button>
        <button type="button" className={styles.toolbarButton} onClick={addLink} aria-label="Add link">
          Link
        </button>
        <button type="button" className={styles.toolbarButton} onClick={addImage} aria-label="Add image">
          Image
        </button>
        <button type="button" className={styles.toolbarButton} onClick={() => editor?.chain().focus().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run()} aria-label="Insert table">
          Table
        </button>
      </div>
      <EditorContent editor={editor} />
    </div>
  );
}
