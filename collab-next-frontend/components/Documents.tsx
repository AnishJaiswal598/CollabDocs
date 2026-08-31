import { useState } from "react";
import type { DocumentItem } from "../types/document";
import styles from "./Documents.module.css";

type DocumentsProps = {
  documents: DocumentItem[];
  onCreate: () => void;
  onOpenDocument: (docId: string, title?: string) => void;
};

export default function Documents({
  documents,
  onCreate,
  onOpenDocument,
}: DocumentsProps) {
  const [viewMode, setViewMode] = useState<"grid" | "list">("grid");

  return (
    <>
      <section className={styles.docsHeader}>
        <div>
          <h2>My Documents</h2>
          <p>Manage and access your recent work.</p>
        </div>

        <div className={styles.docsActions}>
          <button
            type="button"
            className={`${styles.viewToggle} ${
              viewMode === "grid" ? styles.activeToggle : ""
            }`}
            onClick={() => setViewMode("grid")}
            aria-label="Grid view"
          >
            ▣
          </button>
          <button
            type="button"
            className={`${styles.viewToggle} ${
              viewMode === "list" ? styles.activeToggle : ""
            }`}
            onClick={() => setViewMode("list")}
            aria-label="List view"
          >
            ≡
          </button>
        </div>
      </section>

      {viewMode === "grid" ? (
        <section className={styles.docsGrid}>
          <article
            className={`${styles.docCard} ${styles.createCard}`}
            onClick={onCreate}
          >
            <div className={styles.docCardIcon}>+</div>
            <h3>Create New Document</h3>
            <p>Start blank or from a template.</p>
          </article>

          {documents.map((doc) => (
            <article
              key={doc.id}
              className={styles.docCard}
              onClick={() => onOpenDocument(doc.id, doc.title)}
              style={{ cursor: "pointer" }}
            >
              <div className={styles.docCardBadge}>{doc.privacy}</div>
              <div className={styles.docCardIcon}>📄</div>
              <h3>{doc.title}</h3>
              <p>{doc.subtitle}</p>
              <div className={styles.docCardFooter}>
                <span className={styles.docMeta}>{doc.lastEdited}</span>
                <div className={styles.avatarStack}>
                  {doc.avatars.map((avatar) => (
                    <span key={avatar} className={styles.avatar}>
                      {avatar}
                    </span>
                  ))}
                </div>
              </div>
            </article>
          ))}
        </section>
      ) : (
        <section className={styles.docsList}>
          <div className={`${styles.docRow} ${styles.docRowHeader}`}>
            <span>Document</span>
            <span>Last edited</span>
            <span>Access</span>
          </div>
          <div
            className={`${styles.docRow} ${styles.createRow}`}
            onClick={onCreate}
          >
            <div className={styles.rowTitle}>
              <span className={`${styles.docCardIcon} ${styles.smallIcon}`}>
                +
              </span>
              <div>
                <strong>Create New Document</strong>
                <div className={styles.docLabel}>
                  Start blank or from a template
                </div>
              </div>
            </div>
            <span>-</span>
            <span className={styles.badge}>New</span>
          </div>
          {documents.map((doc) => (
            <div
              key={doc.id}
              className={styles.docRow}
              onClick={() => onOpenDocument(doc.id, doc.title)}
              style={{ cursor: "pointer" }}
            >
              <div className={styles.rowTitle}>
                <span className={`${styles.docCardIcon} ${styles.smallIcon}`}>
                  📄
                </span>
                <div>
                  <strong>{doc.title}</strong>
                  <div className={styles.docLabel}>{doc.subtitle}</div>
                </div>
              </div>
              <span>{doc.lastEdited}</span>
              <span className={styles.badge}>{doc.privacy}</span>
            </div>
          ))}
        </section>
      )}
    </>
  );
}
