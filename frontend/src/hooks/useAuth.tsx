import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from "react";
import { api, setToken, type User } from "../api/client";

const KEY = "foodapp_token";
const read = () => { try { return localStorage.getItem(KEY); } catch { return null; } };
const write = (t: string | null) => { try { t ? localStorage.setItem(KEY, t) : localStorage.removeItem(KEY); } catch { /* storage unavailable */ } };

interface AuthValue {
  user: User | null;
  ready: boolean;
  loginWithGoogle: (credential: string) => Promise<void>;
  logout: () => void;
}
const Ctx = createContext<AuthValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [ready, setReady] = useState(false);

  const logout = useCallback(() => { setToken(null); write(null); setUser(null); }, []);

  // Restore a saved session on load.
  useEffect(() => {
    const saved = read();
    if (!saved) { setReady(true); return; }
    setToken(saved);
    api.me().then(setUser).catch(logout).finally(() => setReady(true));
  }, [logout]);

  const loginWithGoogle = useCallback(async (credential: string) => {
    const res = await api.loginWithGoogle(credential);
    setToken(res.token);
    write(res.token);
    setUser(res.user);
  }, []);

  return <Ctx.Provider value={{ user, ready, loginWithGoogle, logout }}>{children}</Ctx.Provider>;
}

export function useAuth() {
  const v = useContext(Ctx);
  if (!v) throw new Error("useAuth must be used inside AuthProvider");
  return v;
}
