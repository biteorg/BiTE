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
  passphrase?: string;
  primeP?: number;
  primeQ?: number;
  publicE?: number;
  message?: number;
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

export type TMathsWalletScheme = "CAESAR" | "PYTHAGORAS" | "POLYNOMIAL" | "BRAINWALLET" | "RSA";

export const SCHEME_NAMES: Record<TMathsWalletScheme, string> = {
  CAESAR: "Caesar cipher",
  PYTHAGORAS: "Pythagoras",
  POLYNOMIAL: "Polynomial chain",
  BRAINWALLET: "Brainwallet",
  RSA: "Small RSA",
};

/** Wiki page that explains the maths behind each scheme. */
export const SCHEME_WIKI_SLUG: Record<TMathsWalletScheme, string> = {
  CAESAR: "caesar-cipher",
  PYTHAGORAS: "pythagorean-theorem",
  POLYNOMIAL: "polynomial-chains",
  BRAINWALLET: "brainwallets",
  RSA: "rsa",
};

/** Info page used when a wallet has no info page of its own. */
export const defaultInfoSlug = (scheme: TMathsWalletScheme): string =>
  `wallet-info-${scheme.toLowerCase()}`;

export const SCHEME_LEVEL: Record<TMathsWalletScheme, number> = {
  CAESAR: 1,
  PYTHAGORAS: 1,
  POLYNOMIAL: 1,
  BRAINWALLET: 2,
  RSA: 2,
};

/** True when the wallet's answer is a whole number rather than words. */
export const isNumericScheme = (scheme: TMathsWalletScheme) =>
  scheme === "PYTHAGORAS" || scheme === "POLYNOMIAL" || scheme === "RSA";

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

// ---- Level 2 helpers (same maths as the server) ----

/** Lower-case and collapse spaces, as the server does before hashing. */
export const normalisePhrase = (s: string) => s.toLowerCase().trim().split(/\s+/).filter(Boolean).join(" ");

const toHex = (buf: ArrayBuffer) =>
  Array.from(new Uint8Array(buf))
    .map((b) => b.toString(16).padStart(2, "0"))
    .join("");

/** SHA-256(phrase) = the brainwallet's private key, and SHA-256 of that = its fingerprint. */
export const brainwalletHashes = async (phrase: string) => {
  const key = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(normalisePhrase(phrase)));
  const fingerprint = await crypto.subtle.digest("SHA-256", key);
  return { privateKey: toHex(key), fingerprint: toHex(fingerprint) };
};

export const brainwalletClue = (fingerprint: string) => `Fingerprint SHA-256(SHA-256(phrase)) = ${fingerprint}`;

const modPow = (base: bigint, exp: bigint, mod: bigint) => {
  let result = 1n;
  base %= mod;
  while (exp > 0n) {
    if (exp & 1n) result = (result * base) % mod;
    base = (base * base) % mod;
    exp >>= 1n;
  }
  return result;
};

const gcd = (a: bigint, b: bigint): bigint => (b === 0n ? a : gcd(b, a % b));

/** Deterministic Miller-Rabin for numbers below 3.3 × 10^24. */
export const isPrime = (n: number) => {
  if (!Number.isSafeInteger(n) || n < 2) return false;
  const N = BigInt(n);
  for (const p of [2n, 3n, 5n, 7n, 11n, 13n, 17n, 19n, 23n, 29n, 31n, 37n]) {
    if (N === p) return true;
    if (N % p === 0n) return false;
  }
  let d = N - 1n;
  let r = 0;
  while ((d & 1n) === 0n) {
    d >>= 1n;
    r++;
  }
  for (const a of [2n, 3n, 5n, 7n, 11n, 13n, 17n, 19n, 23n, 29n, 31n, 37n]) {
    let x = modPow(a, d, N);
    if (x === 1n || x === N - 1n) continue;
    let composite = true;
    for (let i = 1; i < r; i++) {
      x = (x * x) % N;
      if (x === N - 1n) {
        composite = false;
        break;
      }
    }
    if (composite) return false;
  }
  return true;
};

export const RSA_MAX_MODULUS = 1_000_000_000_000;

/** Checks an RSA setup like the server does; returns the clue or the problem. */
export const rsaPuzzle = (p: number, q: number, e: number, m: number): { clue?: string; error?: string } => {
  if (!isPrime(p) || !isPrime(q)) return { error: "p and q must both be prime." };
  if (p === q) return { error: "p and q must be different primes." };
  const n = BigInt(p) * BigInt(q);
  if (n > BigInt(RSA_MAX_MODULUS)) return { error: `n = p×q = ${n} is above the limit of 10¹².` };
  const E = BigInt(e || 65537);
  const phi = (BigInt(p) - 1n) * (BigInt(q) - 1n);
  if (E < 3n || E >= phi || gcd(E, phi) !== 1n)
    return { error: `e must be between 3 and φ(n)−1 = ${phi - 1n} and share no factor with φ(n) = ${phi}.` };
  if (!Number.isSafeInteger(m) || m < 2 || BigInt(m) >= n) return { error: `The message m must be between 2 and n−1 = ${n - 1n}.` };
  const c = modPow(BigInt(m), E, n);
  return { clue: `n = ${n}, e = ${E}, c = ${c}. Find the message m.` };
};

// ---- Lightning Maths Wallets (balances on BHS, moved by Blink) ----

export type TLedgerAccount = {
  id: string;
  kind: string;
  balanceSats: number;
  status: "ACTIVE" | "FROZEN";
};

export type TLedgerEntry = {
  id: string;
  kind: "RECEIVE" | "SEND" | "TRANSFER_IN" | "TRANSFER_OUT" | "REVERSAL" | "GIFT";
  amountSats: number;
  status: "PENDING" | "SETTLED" | "FAILED";
  counterparty: string;
  info: string;
  createdAt: string;
};

export type TLedgerDevice = {
  id: string;
  publicKey: string;
  label: string;
  canSendAt: string;
  lastUsedAt: string | null;
  createdAt: string;
};

export type TLedgerView = {
  account: TLedgerAccount;
  capSats: number;
  entries: TLedgerEntry[];
  needsSignature: boolean;
  devices: TLedgerDevice[];
};

export type TLedgerInvoice = {
  id: string;
  amountSats: number;
  paymentRequest: string;
  status: "PENDING" | "PAID" | "EXPIRED";
  expiresAt: string;
};

// ---- Puzzle wallets (Levels 1-2): each user's own copy ----

export type TUserPuzzle = {
  id: string;
  clue: string;
  hint: string;
  crackedAt: string | null;
  giftSats: number;
};

export type TPuzzleWalletView = TLedgerView & {
  puzzle: TUserPuzzle;
  cracked: boolean;
  giftsLeft: number;
  giftSats: number;
  ledgerKind: string;
};
