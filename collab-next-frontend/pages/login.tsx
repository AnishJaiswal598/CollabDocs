import { useRouter } from "next/router";
import { useEffect, useState } from "react";
import Layout from "../components/Layout";
import styles from "../components/AuthModal.module.css";
import { useAuth } from "../src/context/AuthContext";

export default function LoginPage() {
  const router = useRouter();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [errorMessage, setErrorMessage] = useState("");
  const [successMessage, setSuccessMessage] = useState("");

  const auth = useAuth();

  useEffect(() => {
    if (auth?.accessToken || auth?.user) {
      router.replace("/");
    }
  }, [router, auth]);

  const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();

    const email = username.trim();
    const pwd = password.trim();

    if (!email || !pwd) {
      setErrorMessage("Please enter both username and password.");
      setSuccessMessage("");
      return;
    }

    setErrorMessage("");
    setSuccessMessage("");

    try {
      await auth.login(email, pwd);
      setSuccessMessage("Login successful.");
      router.push("/");
    } catch (err: any) {
      setErrorMessage(err?.message || "Login failed");
    }
  };

  return (
    <Layout>
      <div className={styles.overlay}>
        <div
          className={styles.modal}
          onClick={(event) => event.stopPropagation()}
        >
          <div className={styles.header}>
            <div>
              <h2 className={styles.title}>Welcome back</h2>
              <p className={styles.description}>
                Sign in with your email to continue collaborating.
              </p>
            </div>
          </div>

          <button
            type="button"
            className={styles.googleButton}
            onClick={() =>
              (window.location.href = `${process.env.NEXT_PUBLIC_API_BASE || "http://localhost:8080"}/auth/google?returnTo=/`)
            }
          >
            Continue with Google
          </button>

          <div className={styles.divider}>OR SIGN IN WITH EMAIL</div>

          {(errorMessage || successMessage) && (
            <div
              className={`${styles.formMessage} ${
                errorMessage ? styles.error : styles.success
              }`}
              role="alert"
            >
              {errorMessage || successMessage}
            </div>
          )}

          <form onSubmit={handleSubmit}>
            <label className={styles.fieldLabel} htmlFor="username">
              Username
            </label>
            <input
              id="username"
              className={styles.input}
              type="text"
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              placeholder="John Doe"
            />

            <label className={styles.fieldLabel} htmlFor="password">
              Password
            </label>
            <input
              id="password"
              className={styles.input}
              type="password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              placeholder="••••••••"
            />

            <div className={styles.actions}>
              <button type="submit" className={styles.submitButton}>
                Sign In
              </button>
            </div>
          </form>

          <div className={styles.switchArea}>
            <span>Don't have an account?</span>
            <button
              type="button"
              className={styles.switchLink}
              onClick={() => router.push("/signup")}
            >
              Sign Up
            </button>
          </div>
        </div>
      </div>
    </Layout>
  );
}
