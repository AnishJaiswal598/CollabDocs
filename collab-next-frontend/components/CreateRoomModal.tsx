import { useState } from "react";
import styles from "./JoinRoomModal.module.css";

type CreateRoomModalProps = {
  onClose: () => void;
  onCreate: (title: string) => Promise<void> | void;
};

export default function CreateRoomModal({
  onClose,
  onCreate,
}: CreateRoomModalProps) {
  const [title, setTitle] = useState("");
  const [error, setError] = useState("");
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleSubmit = async () => {
    const trimmedTitle = title.trim();
    if (!trimmedTitle) {
      setError("Please enter a document name.");
      return;
    }

    setError("");
    setIsSubmitting(true);
    try {
      await onCreate(trimmedTitle);
    } catch (e) {
      console.log(e);
      setError("Could not create the room. Please try again.");
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className={styles.overlay} onClick={onClose}>
      <div
        className={styles.modal}
        onClick={(event) => event.stopPropagation()}
      >
        <div className={styles.header}>
          <div>
            <h2 className={styles.title}>Create a Document Room</h2>
            <p className={styles.description}>
              Give your new collaboration room a name and save it. You can join
              it later from the document list or by room code.
            </p>
          </div>
          <button
            className={styles.closeButton}
            type="button"
            onClick={onClose}
            aria-label="Close modal"
          >
            ×
          </button>
        </div>

        <label className={styles.fieldLabel} htmlFor="document-title">
          Document Name
        </label>
        <input
          id="document-title"
          className={styles.input}
          type="text"
          placeholder="My Room"
          value={title}
          onChange={(event) => {
            setTitle(event.target.value);
            if (error) setError("");
          }}
          disabled={isSubmitting}
          autoFocus
        />

        {error ? (
          <p
            style={{
              color: "#fca5a5",
              marginTop: "-0.75rem",
              marginBottom: "1rem",
            }}
          >
            {error}
          </p>
        ) : null}

        <div className={styles.actions}>
          <button
            type="button"
            className={styles.cancelButton}
            onClick={onClose}
            disabled={isSubmitting}
          >
            Cancel
          </button>
          <button
            type="button"
            className={styles.joinButton}
            onClick={handleSubmit}
            disabled={isSubmitting}
          >
            {isSubmitting ? "Creating..." : "Create"}
          </button>
        </div>
      </div>
    </div>
  );
}
