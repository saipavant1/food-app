import { useEffect, useRef, useState } from "react";
import { useAuth } from "../hooks/useAuth";

const SRC = "https://accounts.google.com/gsi/client";
const CLIENT_ID = import.meta.env.VITE_GOOGLE_CLIENT_ID as string | undefined;

/* eslint-disable @typescript-eslint/no-explicit-any */
function loadScript(): Promise<void> {
  if ((window as any).google?.accounts?.id) return Promise.resolve();
  return new Promise((resolve, reject) => {
    const s = document.createElement("script");
    s.src = SRC; s.async = true;
    s.onload = () => resolve();
    s.onerror = () => reject(new Error("Could not load Google sign-in"));
    document.head.appendChild(s);
  });
}

export default function GoogleSignInButton() {
  const ref = useRef<HTMLDivElement>(null);
  const { loginWithGoogle } = useAuth();
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!CLIENT_ID) { setError("VITE_GOOGLE_CLIENT_ID is not set"); return; }
    loadScript()
      .then(() => {
        const g = (window as any).google.accounts.id;
        g.initialize({
          client_id: CLIENT_ID,
          callback: (r: { credential: string }) => loginWithGoogle(r.credential).catch((e) => setError(e.message)),
        });
        g.renderButton(ref.current, { theme: "outline", size: "large", text: "signin_with" });
      })
      .catch((e) => setError(e.message));
  }, [loginWithGoogle]);

  return (
    <div>
      <div ref={ref} />
      {error && <p className="error">{error}</p>}
    </div>
  );
}
