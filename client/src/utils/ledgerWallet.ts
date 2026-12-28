// Shared bits for the Lightning Maths Wallets pages.

// `sign(action, body)` returns the signature headers for a request, or
// undefined when that request needs none.
export type TSigner = (action: string, body: string) => Record<string, string> | undefined;

export const short = (s: string) => (s.length > 16 ? `${s.slice(0, 8)}…${s.slice(-6)}` : s);

export const inputClass =
  "w-full rounded-md border border-(--border) bg-(--background) px-3 py-2 text-sm text-(--foreground)";
export const buttonClass =
  "inline-flex items-center justify-center gap-2 rounded-md bg-(--primary) px-4 py-2 text-sm font-medium text-(--primary-foreground) hover:bg-(--primary-hover) disabled:opacity-50";
