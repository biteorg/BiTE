export type TMathsWalletPageKind = "WIKI" | "WALLET_INFO" | "FACTS";

export type TMathsWalletPage = {
  id: string;
  slug: string;
  kind: TMathsWalletPageKind;
  title: string;
  level: number;
  buildsOn: string;
  bodyMarkdown?: string;
  updatedByUserID: string;
  createdAt: string;
  updatedAt: string;
};

export type TPutMathsWalletPage = {
  slug: string;
  kind: TMathsWalletPageKind;
  title: string;
  level: number;
  buildsOn: string[];
  bodyMarkdown: string;
};

export const MATHS_LEVEL_NAMES: Record<number, string> = {
  0: "Foundations",
  1: "Dangerously Simple",
  2: "Somewhat Practical",
  3: "Current Standard",
  4: "Future Standard?",
};

export const MATHS_KIND_NAMES: Record<TMathsWalletPageKind, string> = {
  WIKI: "Maths wiki",
  WALLET_INFO: "Wallet info",
  FACTS: "Maths facts",
};

export const splitBuildsOn = (buildsOn?: string): string[] =>
  (buildsOn ?? "")
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);

export type TMathsWalletStatus = "ACTIVE" | "PAUSED" | "CRACKED";
export type TMathsWalletPayoutStatus =
  | "PENDING"
  | "HELD"
  | "SENDING"
  | "IN_FLIGHT"
  | "COMPLETED"
  | "FAILED";

export type TMathsWalletPayout = {
  id: string;
  mathsWalletID: string;
  userID: string;
  address: string;
  amountSats: number;
  status: TMathsWalletPayoutStatus;
  info: string;
  createdAt: string;
  updatedAt: string;
};

export type TMathsWallet = {
  id: string;
  slug: string;
  title: string;
  level: number;
  scheme: TMathsWalletScheme;
  network: "LIGHTNING" | "MAINCHAIN";
  clue: string;
  hint: string;
  balanceSats: number;
  status: TMathsWalletStatus;
  infoSlug: string;
  factsSlug: string;
  crackedAt: string | null;
  createdAt: string;
  updatedAt: string;
  agreed?: boolean;
  crackedByMe?: boolean;
  myPayout?: TMathsWalletPayout;
  crackedByUserID?: string;
  latestPayout?: TMathsWalletPayout;
};

export type TPutMathsWallet = {
  slug: string;
  title: string;
  level: number;
  scheme: TMathsWalletScheme;
  network: "LIGHTNING" | "MAINCHAIN";
  answer?: string;
  shift?: number;
  sideA?: number;
  sideB?: number;
  sideC?: number;
  hiddenSide?: "A" | "B" | "C";
  coefficients?: number[];
  hint: string;
  balanceSats: number;
  status: "ACTIVE" | "PAUSED";
  infoSlug: string;
  factsSlug: string;
};

export const PAYOUT_STATUS_TEXT: Record<TMathsWalletPayoutStatus, string> = {
  PENDING: "Being prepared",
  HELD: "On hold",
  SENDING: "Sending",
  IN_FLIGHT: "Settling on Lightning",
  COMPLETED: "Paid",
  FAILED: "Failed",
};

/** Same maths as the server: E(x) = (x + k) mod 26 on A-Z, other characters kept. */
export const caesarEncrypt = (plain: string, shift: number): string => {
  const k = (((shift % 26) + 26) % 26);
  return plain
    .toUpperCase()
    .replace(/[A-Z]/g, (ch) =>
      String.fromCharCode(65 + ((ch.charCodeAt(0) - 65 + k) % 26)),
    );
};

export type TMathsWalletScheme = "CAESAR" | "PYTHAGORAS" | "POLYNOMIAL";

export const SCHEME_NAMES: Record<TMathsWalletScheme, string> = {
  CAESAR: "Caesar cipher",
  PYTHAGORAS: "Pythagoras",
  POLYNOMIAL: "Polynomial chain",
};

/** True when the wallet's answer is a whole number rather than words. */
export const isNumericScheme = (scheme: TMathsWalletScheme) => scheme !== "CAESAR";

/** Same clue as the server builds for a Pythagoras wallet. */
export const pythagorasClue = (a: number, b: number, c: number, hidden: "A" | "B" | "C") => {
  const show = (name: string, v: number, h: boolean) => (h ? `${name} = ?` : `${name} = ${v}`);
  return `Right triangle: ${show("leg a", a, hidden === "A")}, ${show("leg b", b, hidden === "B")}, ${show(
    "hypotenuse c",
    c,
    hidden === "C",
  )}`;
};

/** f(x) for coefficients c0..cn, lowest power first (Horner's method). */
export const evalPolynomial = (coeffs: number[], x: number) =>
  coeffs.reduceRight((acc, c) => acc * x + c, 0);

/** Same clue as the server builds for a polynomial-chain wallet: f(1)..f(5), f(6) = ? */
export const polynomialClue = (coeffs: number[]) =>
  [1, 2, 3, 4, 5].map((x) => `f(${x}) = ${evalPolynomial(coeffs, x)}`).join(", ") + ", f(6) = ?";
