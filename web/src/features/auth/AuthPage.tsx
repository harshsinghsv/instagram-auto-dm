import { useState, type FormEvent } from "react";
import { Send, ArrowRight, Eye } from "lucide-react";
import { useAuth } from "@/context/AuthContext";
import { Card } from "@/components/ui/Card";
import { Input } from "@/components/ui/Input";
import { Button } from "@/components/ui/Button";

export function AuthPage() {
  const { login, signup, enterDemo } = useAuth();
  const [mode, setMode] = useState<"login" | "signup">("login");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      if (mode === "login") await login(email, password);
      else await signup(email, password, name);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Authentication failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center p-4 bg-background text-foreground">
      <div className="w-full max-w-[390px] space-y-5">
        <div className="flex items-center gap-2.5 justify-center">
          <div className="flex size-9 items-center justify-center rounded-[10px] bg-primary text-primary-foreground">
            <Send className="size-4" />
          </div>
          <div>
            <p className="text-base font-semibold tracking-tight leading-none">ReplyFlow</p>
            <p className="text-[11px] font-mono text-muted-foreground mt-0.5">
              Instagram Private Replies Console
            </p>
          </div>
        </div>

        <Card className="p-6 space-y-4">
          <div>
            <h1 className="text-lg font-semibold tracking-tight">
              {mode === "login" ? "Sign in" : "Create account"}
            </h1>
            <p className="text-xs text-muted-foreground mt-0.5">
              {mode === "login"
                ? "Connect your Go engine to manage rules, webhooks, and delivery logs."
                : "Start automating Instagram comment-to-DM workflows locally."}
            </p>
          </div>

          <form onSubmit={handleSubmit} className="space-y-3">
            {mode === "signup" && (
              <div className="space-y-1">
                <label className="text-xs font-medium text-muted-foreground">Name</label>
                <Input
                  required
                  placeholder="Harsh Singh"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                />
              </div>
            )}
            <div className="space-y-1">
              <label className="text-xs font-medium text-muted-foreground">Email</label>
              <Input
                required
                type="email"
                placeholder="you@domain.com"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
              />
            </div>
            <div className="space-y-1">
              <label className="text-xs font-medium text-muted-foreground">Password</label>
              <Input
                required
                type="password"
                minLength={8}
                placeholder="••••••••"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
              />
            </div>

            {error && (
              <p className="rounded-[8px] border border-danger/30 bg-danger/10 px-3 py-2 text-xs text-danger">
                {error}
              </p>
            )}

            <Button type="submit" variant="primary" className="w-full justify-center" disabled={loading}>
              {loading ? "Working…" : mode === "login" ? "Sign in" : "Create account"}
              <ArrowRight className="size-3.5" />
            </Button>
          </form>

          <div className="relative py-1">
            <div className="absolute inset-0 flex items-center">
              <div className="w-full border-t border-border" />
            </div>
            <div className="relative flex justify-center">
              <span className="bg-card px-2 font-mono text-[10px] uppercase tracking-[0.08em] text-muted-foreground">
                or
              </span>
            </div>
          </div>

          <Button variant="outline" className="w-full justify-center" onClick={enterDemo}>
            <Eye className="size-3.5" />
            Explore with sample data
          </Button>
        </Card>

        <p className="text-center text-xs text-muted-foreground">
          {mode === "login" ? "Need an account?" : "Already have an account?"}{" "}
          <button
            type="button"
            onClick={() => {
              setMode(mode === "login" ? "signup" : "login");
              setError("");
            }}
            className="text-foreground font-medium hover:underline cursor-pointer"
          >
            {mode === "login" ? "Sign up" : "Sign in"}
          </button>
        </p>
      </div>
    </div>
  );
}
