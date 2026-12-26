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
}

export const mathsWalletAPI = new MathsWalletAPI();
