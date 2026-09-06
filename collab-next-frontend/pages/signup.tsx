import { useRouter } from "next/router";
import { useEffect, useState } from "react";
import Layout from "../components/Layout";
import styles from "../components/AuthModal.module.css";
import { useAuth } from "../src/context/AuthContext";
import { API_BASE } from "../src/lib/config";

const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export default function SignupPage() {
  const router = useRouter();
  const [fullName, setFullName] = useState("");
  const [email, setEmail] = useState("");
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

    if (!fullName.trim()) {
      setErrorMessage("Please enter your full name.");
      setSuccessMessage("");
      return;
    }

    if (!emailPattern.test(email.trim())) {
      setErrorMessage("Please enter a valid email address.");
      setSuccessMessage("");
      return;
    }

    const hasUppercase = /[A-Z]/.test(password);
    const hasNumber = /\d/.test(password);
    const hasSpecialCharacter = /[^A-Za-z0-9]/.test(password);

    if (
      password.length < 8 ||
      !hasUppercase ||
      !hasNumber ||
      !hasSpecialCharacter
    ) {
      setErrorMessage(
        "Password must be at least 8 characters long and include an uppercase letter, a number, and a special character.",
      );
      setSuccessMessage("");
      return;
    }

    setErrorMessage("");
    setSuccessMessage("");

    try {
      await auth.signup(fullName.trim(), email.trim(), password);
      setSuccessMessage("Account created successfully.");
      router.push("/");
    } catch (err: any) {
      setErrorMessage(err?.message || "Signup failed");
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
              <h2 className={styles.title}>Create your account</h2>
              <p className={styles.description}>
                Start collaborating on documents seamlessly.
              </p>
            </div>
          </div>

          <button
            type="button"
            className={styles.googleButton}
            onClick={() =>
              (window.location.href = `${API_BASE}/auth/google?returnTo=/`)
            }
          >
            Continue with Google
          </button>

          <div className={styles.divider}>OR SIGN UP WITH EMAIL</div>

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
            <label className={styles.fieldLabel} htmlFor="full-name">
              Full Name
            </label>
            <input
              id="full-name"
              className={styles.input}
              type="text"
              value={fullName}
              onChange={(event) => setFullName(event.target.value)}
              placeholder="John Doe"
            />

            <label className={styles.fieldLabel} htmlFor="email-address">
              Email address
            </label>
            <input
              id="email-address"
              className={styles.input}
              type="email"
              value={email}
              onChange={(event) => setEmail(event.target.value)}
              placeholder="name@company.com"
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
                Sign Up
              </button>
            </div>
          </form>

          <div className={styles.switchArea}>
            <span>Already have an account?</span>
            <button
              type="button"
              className={styles.switchLink}
              onClick={() => router.push("/login")}
            >
              Log In
            </button>
          </div>
        </div>
      </div>
    </Layout>
  );
}
