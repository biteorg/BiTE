import { mathsWalletAPI } from "../api/mathsWallet";

// Shared bits for the Lightning Maths Wallets pages.

// `sign(action, body)` returns the signature headers for a request, or
// undefined when that request needs none.
export type TSigner = (action: string, body: string) => Record<string, string> | undefined;

export const short = (s: string) => (s.length > 16 ? `${s.slice(0, 8)}…${s.slice(-6)}` : s);

export const inputClass =
  "w-full rounded-md border border-(--border) bg-(--background) px-3 py-2 text-sm text-(--foreground)";
export const buttonClass =
  "inline-flex items-center justify-center gap-2 rounded-md bg-(--primary) px-4 py-2 text-sm font-medium text-(--primary-foreground) hover:bg-(--primary-hover) disabled:opacity-50";

/** How a wallet page talks to its ledger: one call per action. */
 
export type TLedgerCall = (action: string, method: "GET" | "POST", path: string, body?: string) => Promise<any>;

/** Plain requests with optional signature headers (Hub, Seed, puzzle wallets). */
export const headerCall =
  (kind: string, sign: TSigner): TLedgerCall =>
  (action, method, path, body) =>
    mathsWalletAPI.ledgerRequest(kind, method, path, body, sign(action, body ?? ""));
