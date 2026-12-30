import { SERVER_URL } from "../constants/urls";
import type {
  TMathsWalletPageKind,
  TPutMathsWallet,
  TPutMathsWalletPage,
} from "../types/mathsWallet";

const jsonOrThrow = async (response: Response) => {
  if (!response.ok) {
    const error = await response.json().catch(() => ({}));
    throw new Error(error.message || `Request failed (${response.status})`);
  }
  return await response.json();
};

class MathsWalletAPI {
  getPages = async ({ kind }: { kind?: TMathsWalletPageKind }) => {
    const query = kind ? `?kind=${kind}` : "";
    const response = await fetch(`${SERVER_URL}/mathswallet/pages${query}`, {
      method: "GET",
      headers: { "Content-type": "application/json" },
    });
    return jsonOrThrow(response);
  };

  getPage = async ({ slug }: { slug: string }) => {
    const response = await fetch(
      `${SERVER_URL}/mathswallet/pages/${encodeURIComponent(slug)}`,
      { method: "GET", headers: { "Content-type": "application/json" } },
    );
    return jsonOrThrow(response);
  };

  putPage = async ({ slug, ...body }: TPutMathsWalletPage) => {
    const response = await fetch(
      `${SERVER_URL}/mathswallet/pages/${encodeURIComponent(slug)}`,
      {
        method: "PUT",
        body: JSON.stringify(body),
        headers: { "Content-type": "application/json" },
      },
    );
    return jsonOrThrow(response);
  };

  private send = async (method: string, path: string, body?: unknown) => {
    const response = await fetch(`${SERVER_URL}/mathswallet${path}`, {
      method,
      body: body === undefined ? undefined : JSON.stringify(body),
      headers: { "Content-type": "application/json" },
    });
    return jsonOrThrow(response);
  };

  getWallets = async () => this.send("GET", "/wallets");

  getWallet = async ({ slug }: { slug: string }) =>
    this.send("GET", `/wallets/${encodeURIComponent(slug)}`);

  agreeWallet = async ({ slug }: { slug: string }) =>
    this.send("POST", `/wallets/${encodeURIComponent(slug)}/agree`, {});

  crackWallet = async ({ slug, answer }: { slug: string; answer: string }) =>
    this.send("POST", `/wallets/${encodeURIComponent(slug)}/crack`, { answer });

  claimWalletPrize = async ({ slug }: { slug: string }) =>
    this.send("POST", `/wallets/${encodeURIComponent(slug)}/claim`, {});

  adminGetWallets = async () => this.send("GET", "/admin/wallets");

  adminGetAnalytics = async () => this.send("GET", "/admin/analytics");

  recordLinkClick = async ({ href, pageSlug }: { href: string; pageSlug: string }) => {
    const response = await fetch(`${SERVER_URL}/mathswallet/link-click`, {
      method: "POST",
      body: JSON.stringify({ href, pageSlug }),
      headers: { "Content-type": "application/json" },
      keepalive: true,
    });
    if (!response.ok) throw new Error(`Link click not recorded (${response.status})`);
  };

  adminPutWallet = async ({ slug, ...body }: TPutMathsWallet) =>
    this.send("PUT", `/admin/wallets/${encodeURIComponent(slug)}`, body);

  adminSetWalletStatus = async ({
    slug,
    status,
  }: {
    slug: string;
    status: "ACTIVE" | "PAUSED";
  }) =>
    this.send("PATCH", `/admin/wallets/${encodeURIComponent(slug)}/status`, {
      status,
    });

  // ---- Lightning Maths Wallets ----
  getLedger = async (kind: string) => this.send("GET", `/ledger/${kind}`);

  createLedgerInvoice = async (kind: string, amountSats: number) =>
    this.send("POST", `/ledger/${kind}/receive`, { amountSats });

  getLedgerInvoice = async (kind: string, id: string) =>
    this.send("GET", `/ledger/${kind}/invoices/${encodeURIComponent(id)}`);

  linkDevice = async (kind: string, publicKey: string, label: string) =>
    this.send("POST", `/ledger/${kind}/devices`, { publicKey, label });

  removeDevice = async (kind: string, id: string) =>
    this.send("DELETE", `/ledger/${kind}/devices/${encodeURIComponent(id)}`);

  /** POSTs a body exactly as signed; signHeaders approves this body only. */
  sendSigned = async (kind: string, action: "send" | "transfer", body: string, signHeaders: Record<string, string>) => {
    const response = await fetch(`${SERVER_URL}/mathswallet/ledger/${kind}/${action}`, {
      method: "POST",
      body,
      headers: { "Content-type": "application/json", ...signHeaders },
    });
    return jsonOrThrow(response);
  };

  /** Any ledger call, with the body sent exactly as signed. */
  ledgerRequest = async (
    kind: string,
    method: "GET" | "POST" | "DELETE",
    path: string,
    body?: string,
    signHeaders?: Record<string, string>,
  ) => {
    const response = await fetch(`${SERVER_URL}/mathswallet/ledger/${kind}${path}`, {
      method,
      body,
      headers: { "Content-type": "application/json", ...(signHeaders ?? {}) },
    });
    return jsonOrThrow(response);
  };

  // ---- Puzzle wallets: the user's own copy ----
  getMyPuzzleWallet = async (slug: string) => this.send("GET", `/my/${encodeURIComponent(slug)}`);

  crackMyPuzzleWallet = async ({ slug, answer }: { slug: string; answer: string }) =>
    this.send("POST", `/my/${encodeURIComponent(slug)}/crack`, { answer });

  adminGetStats = async () => this.send("GET", "/admin/stats");

  // ---- Launch email (admin) ----
  adminGetLaunchEmail = async () => this.send("GET", "/admin/launch-email");

  adminSendLaunchTest = async (email: string, name: string) =>
    this.send("POST", "/admin/launch-email/test", { email, name });

  adminSendLaunchBatch = async () =>
    this.send("POST", "/admin/launch-email/send", { confirm: "SEND" });

  getBounties = async () => this.send("GET", "/bounties");

  claimBounty = async (kind: string, signature: string) =>
    this.send("POST", `/bounties/${encodeURIComponent(kind.toLowerCase())}/claim`, { signature });

  // ---- Android wallet apps (optional) ----
  getWalletApps = async () => this.send("GET", "/apps");

  downloadWalletApp = async (app: string) =>
    this.send("POST", `/apps/${encodeURIComponent(app.toLowerCase())}/download`);
}

export const mathsWalletAPI = new MathsWalletAPI();
