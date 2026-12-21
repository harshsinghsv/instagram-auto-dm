import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from "react";
import { api, loadStoredSession, saveStoredSession, setUnauthorizedHandler } from "@/lib/api";
import type { AuthSession } from "@/lib/types";

interface AuthContextValue {
  session: AuthSession | null;
  login: (email: string, password: string) => Promise<void>;
  signup: (email: string, password: string, name: string) => Promise<void>;
  enterDemo: () => void;
  logout: () => void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<AuthSession | null>(() => loadStoredSession());

  const logout = useCallback(() => {
    setSession(null);
    saveStoredSession(null);
  }, []);

  useEffect(() => {
    setUnauthorizedHandler(logout);
    return () => setUnauthorizedHandler(null);
  }, [logout]);

  const login = useCallback(async (email: string, password: string) => {
    const next = await api.login(email, password);
    setSession(next);
    saveStoredSession(next);
  }, []);

  const signup = useCallback(async (email: string, password: string, name: string) => {
    const next = await api.signup(email, password, name);
    setSession(next);
    saveStoredSession(next);
  }, []);

  const enterDemo = useCallback(() => {
    const demoSession: AuthSession = {
      token: "demo-local-token",
      user_id: 1,
      email: "harsh@replyflow.app",
      name: "Harsh Singh",
      demo: true,
    };
    setSession(demoSession);
    saveStoredSession(demoSession);
  }, []);

  return (
    <AuthContext.Provider value={{ session, login, signup, enterDemo, logout }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used inside AuthProvider");
  return ctx;
}
