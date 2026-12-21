import { useEffect, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useAuth } from "@/context/AuthContext";
import { api } from "@/lib/api";
import {
  DEMO_ACCOUNTS,
  DEMO_ANALYTICS,
  DEMO_HEALTH,
  DEMO_LOGS,
  DEMO_PRODUCTS,
  DEMO_RULES,
  DEMO_TEMPLATES,
} from "@/lib/demo";
import type {
  AutomationRule,
  DMTemplate,
  DMTemplateInput,
  IGAccount,
  LogItem,
  Product,
  ProductInput,
  RuleInput,
} from "@/lib/types";
import { AppShell } from "@/components/layout/AppShell";
import type { NavRoute } from "@/components/layout/CommandPalette";
import { AuthPage } from "@/features/auth/AuthPage";
import { DashboardPage } from "@/features/dashboard/DashboardPage";
import { RulesPage } from "@/features/rules/RulesPage";
import { CatalogPage } from "@/features/catalog/CatalogPage";
import { SimulatorPage } from "@/features/simulator/SimulatorPage";
import { LogsPage } from "@/features/logs/LogsPage";
import { AccountsPage } from "@/features/accounts/AccountsPage";

export default function App() {
  const { session } = useAuth();
  const qc = useQueryClient();
  const [route, setRoute] = useState<NavRoute>("dashboard");
  const [createRuleOpen, setCreateRuleOpen] = useState(false);
  const [oauthNotice, setOauthNotice] = useState<{ status: "success" | "error"; message: string } | null>(null);

  // Local mutable state exclusively for the clearly-badged sample preview mode
  const [demoRules, setDemoRules] = useState<AutomationRule[]>(DEMO_RULES);
  const [demoProducts, setDemoProducts] = useState<Product[]>(DEMO_PRODUCTS);
  const [demoTemplates, setDemoTemplates] = useState<DMTemplate[]>(DEMO_TEMPLATES);
  const [demoLogs, setDemoLogs] = useState<LogItem[]>(DEMO_LOGS);
  const [demoAccounts, setDemoAccounts] = useState<IGAccount[]>(DEMO_ACCOUNTS);

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const status = params.get("oauth");
    if (status === "success") {
      const acct = params.get("account") || "account";
      setOauthNotice({ status: "success", message: `Connected @${acct} via Meta OAuth.` });
      setRoute("accounts");
      window.history.replaceState({}, "", window.location.pathname);
    } else if (status === "error") {
      const reason = params.get("reason") || "unknown_error";
      setOauthNotice({ status: "error", message: `Instagram OAuth failed: ${reason.replace(/_/g, " ")}.` });
      setRoute("accounts");
      window.history.replaceState({}, "", window.location.pathname);
    }
  }, []);

  const isDemo = Boolean(session?.demo);
  const token = session?.token ?? "";

  const accountsQuery = useQuery({
    queryKey: ["accounts", token],
    queryFn: () => api.listAccounts(token).then((r) => r.accounts),
    enabled: Boolean(session) && !isDemo,
  });

  const accounts = isDemo ? demoAccounts : (accountsQuery.data ?? []);
  const activeAccount = accounts[0] ?? null;

  const rulesQuery = useQuery({
    queryKey: ["rules", activeAccount?.id],
    queryFn: () => api.listRules(token, activeAccount!.id).then((r) => r.rules),
    enabled: Boolean(session) && !isDemo && Boolean(activeAccount),
  });

  const productsQuery = useQuery({
    queryKey: ["products", activeAccount?.id],
    queryFn: () => api.listProducts(token, activeAccount!.id).then((r) => r.products),
    enabled: Boolean(session) && !isDemo && Boolean(activeAccount),
  });

  const templatesQuery = useQuery({
    queryKey: ["templates", activeAccount?.id],
    queryFn: () => api.listTemplates(token, activeAccount!.id).then((r) => r.templates),
    enabled: Boolean(session) && !isDemo && Boolean(activeAccount),
  });

  const analyticsQuery = useQuery({
    queryKey: ["analytics", token],
    queryFn: () => api.analytics(token),
    enabled: Boolean(session) && !isDemo,
    refetchInterval: 15_000,
  });

  const logsQuery = useQuery({
    queryKey: ["logs", token],
    queryFn: () => api.logs(token, 80).then((r) => r.logs),
    enabled: Boolean(session) && !isDemo,
    refetchInterval: 10_000,
  });

  const healthQuery = useQuery({
    queryKey: ["health"],
    queryFn: () => api.health(),
    enabled: Boolean(session) && !isDemo,
    refetchInterval: 15_000,
  });

  if (!session) return <AuthPage />;

  const rules = isDemo ? demoRules : (rulesQuery.data ?? []);
  const products = isDemo ? demoProducts : (productsQuery.data ?? []);
  const templates = isDemo ? demoTemplates : (templatesQuery.data ?? []);
  const logs = isDemo ? demoLogs : (logsQuery.data ?? []);
  const analytics = isDemo
    ? DEMO_ANALYTICS
    : (analyticsQuery.data ?? {
        total_sent: 0,
        total_failed: 0,
        success_rate: 0,
        last_24_hours: 0,
        total_clicks: 0,
        top_posts: [],
      });
  const health = isDemo ? DEMO_HEALTH : (healthQuery.data ?? null);

  const handleOpenNewRule = () => {
    setRoute("rules");
    setCreateRuleOpen(true);
  };

  const handleSaveRule = async (input: RuleInput, editingId?: number) => {
    if (isDemo) {
      if (editingId) {
        setDemoRules((prev) => prev.map((r) => (r.id === editingId ? { ...r, ...input } : r)));
      } else {
        setDemoRules((prev) => [
          {
            id: Date.now(),
            ig_account_id: 1,
            tracked_slug: input.link_url ? Math.random().toString(36).slice(2, 8) : "",
            ...input,
          },
          ...prev,
        ]);
      }
      return;
    }

    if (!activeAccount) throw new Error("Connect an Instagram account first in Accounts.");
    if (editingId) await api.updateRule(token, activeAccount.id, editingId, input);
    else await api.createRule(token, activeAccount.id, input);
    await qc.invalidateQueries({ queryKey: ["rules", activeAccount.id] });
  };

  const handleDeleteRule = async (ruleId: number) => {
    if (isDemo) {
      setDemoRules((prev) => prev.filter((r) => r.id !== ruleId));
      return;
    }
    if (!activeAccount) return;
    await api.deleteRule(token, activeAccount.id, ruleId);
    await qc.invalidateQueries({ queryKey: ["rules", activeAccount.id] });
  };

  const handleToggleRule = async (rule: AutomationRule) => {
    await handleSaveRule(
      {
        name: rule.name,
        post_id: rule.post_id ?? "",
        match_mode: rule.match_mode,
        keywords: rule.keywords,
        dm_message: rule.dm_message,
        public_reply_text: rule.public_reply_text ?? "",
        link_url: rule.link_url ?? "",
        delay_seconds: rule.delay_seconds,
        cooldown_hours: rule.cooldown_hours,
        priority: rule.priority,
        enabled: !rule.enabled,
      },
      rule.id,
    );
  };

  const handleSaveProduct = async (input: ProductInput, editingId?: number) => {
    if (isDemo) {
      if (editingId) {
        setDemoProducts((prev) => prev.map((p) => (p.id === editingId ? { ...p, ...input } : p)));
      } else {
        setDemoProducts((prev) => [{ id: Date.now(), ig_account_id: 1, ...input }, ...prev]);
      }
      return;
    }
    if (!activeAccount) throw new Error("Connect an Instagram account first in Accounts.");
    if (editingId) await api.updateProduct(token, activeAccount.id, editingId, input);
    else await api.createProduct(token, activeAccount.id, input);
    await qc.invalidateQueries({ queryKey: ["products", activeAccount.id] });
  };

  const handleDeleteProduct = async (id: number) => {
    if (isDemo) {
      setDemoProducts((prev) => prev.filter((p) => p.id !== id));
      return;
    }
    if (!activeAccount) return;
    await api.deleteProduct(token, activeAccount.id, id);
    await qc.invalidateQueries({ queryKey: ["products", activeAccount.id] });
  };

  const handleSaveTemplate = async (input: DMTemplateInput, editingId?: number) => {
    if (isDemo) {
      if (editingId) {
        setDemoTemplates((prev) => prev.map((t) => (t.id === editingId ? { ...t, ...input } : t)));
      } else {
        setDemoTemplates((prev) => [{ id: Date.now(), ig_account_id: 1, ...input }, ...prev]);
      }
      return;
    }
    if (!activeAccount) throw new Error("Connect an Instagram account first in Accounts.");
    if (editingId) await api.updateTemplate(token, activeAccount.id, editingId, input);
    else await api.createTemplate(token, activeAccount.id, input);
    await qc.invalidateQueries({ queryKey: ["templates", activeAccount.id] });
  };

  const handleDeleteTemplate = async (id: number) => {
    if (isDemo) {
      setDemoTemplates((prev) => prev.filter((t) => t.id !== id));
      return;
    }
    if (!activeAccount) return;
    await api.deleteTemplate(token, activeAccount.id, id);
    await qc.invalidateQueries({ queryKey: ["templates", activeAccount.id] });
  };

  const handleRetryJob = async (jobId: number) => {
    if (isDemo) {
      setDemoLogs((prev) =>
        prev.map((l) =>
          l.job_id === jobId ? { ...l, status: "pending", error_message: "Requeued for retry" } : l,
        ),
      );
      return;
    }
    await api.retryJob(token, jobId);
    await qc.invalidateQueries({ queryKey: ["logs", token] });
    await qc.invalidateQueries({ queryKey: ["analytics", token] });
  };

  const handleConnectAccount = async (body: {
    ig_business_id: string;
    access_token: string;
    ig_username: string;
    ig_business_name: string;
  }) => {
    if (isDemo) {
      setDemoAccounts((prev) => [
        {
          id: Date.now(),
          ig_business_id: body.ig_business_id,
          username: body.ig_username || body.ig_business_id,
          name: body.ig_business_name,
          platform: "instagram",
          updated_at: new Date().toISOString(),
        },
        ...prev,
      ]);
      return;
    }
    await api.connectAccount(token, body);
    await qc.invalidateQueries({ queryKey: ["accounts", token] });
  };

  const handleDeleteAccount = async (accountId: number) => {
    if (isDemo) {
      setDemoAccounts((prev) => prev.filter((a) => a.id !== accountId));
      return;
    }
    await api.deleteAccount(token, accountId);
    await qc.invalidateQueries({ queryKey: ["accounts", token] });
  };

  const handleStartOAuth = async () => {
    if (isDemo) {
      setOauthNotice({
        status: "success",
        message: "Demo mode: Meta OAuth redirects to Facebook Login when live env vars are configured.",
      });
      return;
    }
    const { auth_url } = await api.startMetaOAuth(token);
    window.location.href = auth_url;
  };

  return (
    <AppShell
      route={route}
      onNavigate={setRoute}
      onNewRule={handleOpenNewRule}
      workspaceHandle={activeAccount?.username || ""}
      activeRulesCount={rules.filter((r) => r.enabled).length}
      failedCount={logs.filter((l) => l.status === "failed").length}
    >
      {route === "dashboard" && (
        <DashboardPage
          userName={session.name}
          analytics={analytics}
          rules={rules}
          logs={logs}
          health={health}
          demoMode={isDemo}
          onNavigate={setRoute}
          onNewRule={handleOpenNewRule}
          onRetryJob={(id) => void handleRetryJob(id)}
        />
      )}
      {route === "rules" && (
        <RulesPage
          rules={rules}
          accountUsername={activeAccount?.username || ""}
          createModalOpen={createRuleOpen}
          onOpenCreate={() => setCreateRuleOpen(true)}
          onCloseCreate={() => setCreateRuleOpen(false)}
          onSaveRule={handleSaveRule}
          onDeleteRule={handleDeleteRule}
          onToggleRule={handleToggleRule}
        />
      )}
      {route === "catalog" && (
        <CatalogPage
          products={products}
          templates={templates}
          onSaveProduct={handleSaveProduct}
          onDeleteProduct={handleDeleteProduct}
          onSaveTemplate={handleSaveTemplate}
          onDeleteTemplate={handleDeleteTemplate}
        />
      )}
      {route === "simulator" && (
        <SimulatorPage
          accountUsername={activeAccount?.username || ""}
          rules={rules}
          demoMode={isDemo}
          onSimulate={(input) => {
            if (!activeAccount) {
              return Promise.reject(new Error("Connect an Instagram account first."));
            }
            return api.simulateRule(token, activeAccount.id, input);
          }}
        />
      )}
      {route === "logs" && (
        <LogsPage logs={logs} onRetryJob={(id) => void handleRetryJob(id)} />
      )}
      {route === "accounts" && (
        <AccountsPage
          accounts={accounts}
          health={health}
          oauthNotice={oauthNotice}
          onDismissNotice={() => setOauthNotice(null)}
          onConnectAccount={handleConnectAccount}
          onDeleteAccount={handleDeleteAccount}
          onStartOAuth={handleStartOAuth}
        />
      )}
    </AppShell>
  );
}
