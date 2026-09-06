import { useState } from "react";
import styles from "./JoinRoomModal.module.css";

type JoinRoomModalProps = {
  onClose: () => void;
  onJoin: (code: string) => void;
};

export default function JoinRoomModal({ onClose, onJoin }: JoinRoomModalProps) {
  const [roomCode, setRoomCode] = useState("");
  const [error, setError] = useState("");

  const handleJoin = () => {
    const trimmedCode = roomCode.trim();
    if (!trimmedCode) {
      setError("Please enter a room code.");
      return;
    }

    setError("");
    onJoin(trimmedCode);
  };

  return (
    <div className={styles.overlay} onClick={onClose}>
      <div
        className={styles.modal}
        onClick={(event) => event.stopPropagation()}
      >
        <div className={styles.header}>
          <div>
            <h2 className={styles.title}>Join a Document Room</h2>
            <p className={styles.description}>
              Enter the unique code provided by your team to access and
              collaborate on the document.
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

        <label className={styles.fieldLabel} htmlFor="room-code">
          Room Code
        </label>
        <input
          id="room-code"
          className={styles.input}
          type="text"
          placeholder="e.g. ALPHA-1234"
          value={roomCode}
          onChange={(event) => {
            setRoomCode(event.target.value);
            if (error) setError("");
          }}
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
          >
            Cancel
          </button>
          <button
            type="button"
            className={styles.joinButton}
            onClick={handleJoin}
          >
            Join →
          </button>
        </div>
      </div>
    </div>
  );
}
