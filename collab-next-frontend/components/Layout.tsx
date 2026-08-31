import Link from "next/link";
import { useRouter } from "next/router";
import { type ReactNode, useState } from "react";
import { useAuth } from "../src/context/AuthContext";
import JoinRoomModal from "./JoinRoomModal";
import styles from "./Layout.module.css";

const navTabs = [
  { id: "mydocs", label: "MyDocs", href: "/" },
  { id: "joinroom", label: "Join Room", href: "/" },
];

const dummyProfileImage =
  "data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='64' height='64' viewBox='0 0 64 64'%3E%3Crect fill='%2360A5FA' width='64' height='64' rx='32'/%3E%3Ccircle fill='%23fff' cx='32' cy='22' r='14'/%3E%3Cpath fill='%23fff' d='M16 52c0-8.8 7.2-16 16-16s16 7.2 16 16'/%3E%3C/svg%3E";

export default function Layout({ children }: { children: ReactNode }) {
  const router = useRouter();
  const [isJoinModalOpen, setIsJoinModalOpen] = useState(false);
  const [isProfileMenuOpen, setIsProfileMenuOpen] = useState(false);

  const auth = useAuth();
  const isLoggedIn = Boolean(auth?.accessToken || auth?.user);

  const handleJoinClick = () => {
    if (!isLoggedIn) {
      // If not logged in, send user to login page instead of opening the modal
      router.push("/login");
      return;
    }

    setIsJoinModalOpen(true);
  };

  const handleCloseJoinModal = () => {
    setIsJoinModalOpen(false);
  };

  const handleJoinRoom = (roomCode: string) => {
    const trimmedCode = roomCode.trim();
    if (!trimmedCode) return;
    setIsJoinModalOpen(false);
    router.push(`/doc/${trimmedCode}`);
  };

  const handleProfileClick = () => {
    setIsProfileMenuOpen((current) => !current);
  };

  const handleLogout = () => {
    setIsProfileMenuOpen(false);
    auth.logout();
    router.replace("/");
  };

  const handleLogin = () => {
    router.push("/login");
  };

  const handleAuthenticate = () => {
    router.push("/login");
  };

  const profileName = auth.user?.name ?? auth.user?.email ?? "Profile";

  return (
    <div className={styles.mainShell}>
      <div className={styles.pageContent}>
        <header className={styles.header}>
          <div className={styles.headerLeft}>
            <Link className={styles.brand} href="/">
              CollabDoc
            </Link>

            <nav className={styles.tabNav} aria-label="Primary navigation">
              {navTabs.map((tab) => {
                if (tab.id === "joinroom") {
                  return (
                    <button
                      key={tab.id}
                      type="button"
                      className={styles.tabButton}
                      onClick={handleJoinClick}
                    >
                      {tab.label}
                    </button>
                  );
                }

                return (
                  <Link
                    key={tab.id}
                    href={tab.href}
                    className={`${styles.tabButton} ${
                      router.pathname === tab.href ? styles.active : ""
                    }`}
                  >
                    {tab.label}
                  </Link>
                );
              })}
            </nav>
          </div>

          <div className={styles.topActions}>
            <input
              type="search"
              className={styles.searchInput}
              placeholder="Search documents"
              aria-label="Search"
            />

            <div className={styles.iconGrid}>
              <button
                type="button"
                className={styles.iconButton}
                title="Settings"
              >
                ⚙
              </button>
              <button type="button" className={styles.iconButton} title="Help">
                ?
              </button>
              <button type="button" className={styles.iconButton} title="Share">
                ⇪
              </button>
              <div className={styles.profileMenuWrapper}>
                {isLoggedIn ? (
                  <button
                    type="button"
                    className={`${styles.iconButton} ${styles.profile}`}
                    title="Profile"
                    aria-haspopup="true"
                    aria-expanded={isProfileMenuOpen}
                    onClick={handleProfileClick}
                  >
                    <img
                      className={styles.profileImage}
                      src={dummyProfileImage}
                      alt="Profile"
                    />
                  </button>
                ) : (
                  <button
                    type="button"
                    className={styles.loginButton}
                    onClick={handleLogin}
                  >
                    Login
                  </button>
                )}

                {isLoggedIn && isProfileMenuOpen ? (
                  <div className={styles.profileMenuDropdown}>
                    <div className={styles.profileMenuItem}>{profileName}</div>
                    <button
                      type="button"
                      className={styles.profileMenuItem}
                      onClick={handleLogout}
                    >
                      Logout
                    </button>
                  </div>
                ) : null}
              </div>
            </div>
          </div>
        </header>

        {children}
      </div>

      <footer className={styles.footer}>
        <span>© 2024 CollabDoc Platform. All rights reserved.</span>
        <span>
          <a href="#">Privacy Policy</a>
          <a href="#">Terms of Service</a>
          <a href="#">Contact Support</a>
        </span>
      </footer>

      {isJoinModalOpen && (
        <JoinRoomModal onClose={handleCloseJoinModal} onJoin={handleJoinRoom} />
      )}
    </div>
  );
}
