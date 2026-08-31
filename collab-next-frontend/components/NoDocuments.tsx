import styles from "./NoDocuments.module.css";

type NoDocumentsProps = {
  onCreate: () => void;
};

export default function NoDocuments({ onCreate }: NoDocumentsProps) {
  return (
    <section className={styles.heroCard}>
      <div className={styles.iconBox}>📄</div>
      <h2>My Documents</h2>
      <p>
        No documents yet. Create your first collaborative document and start
        working with your team.
      </p>
      <div className={styles.actionRow}>
        <button
          type="button"
          className={styles.primaryButton}
          onClick={onCreate}
        >
          Create New
        </button>
      </div>
    </section>
  );
}
