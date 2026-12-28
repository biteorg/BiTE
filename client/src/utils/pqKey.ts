import { mnemonicToSeedSync } from "@scure/bip39";
import { ml_dsa44 } from "@noble/post-quantum/ml-dsa.js";
import { slh_dsa_sha2_128s } from "@noble/post-quantum/slh-dsa.js";
import { sha256, sha512 } from "@noble/hashes/sha2.js";
import { bytesToHex, hexToBytes, utf8ToBytes } from "@noble/hashes/utils.js";
import { mathsWalletAPI } from "../api/mathsWallet";
import { hubMessage } from "./hubKey";
import { normaliseWords } from "./seedKey";
import type { TLedgerCall } from "./ledgerWallet";

// Level 4 wallets: 12 BIP-39 words -> 512-bit seed -> a post-quantum key.
//   Lattice wallet: ML-DSA-44 (FIPS 204), key seed = SHA-256("BHS-MW-lattice" || seed)
//   Hash wallet:    SLH-DSA-SHA2-128s (FIPS 205), key seed = first 48 bytes of SHA-512("BHS-MW-hash" || seed)
// Only the derived key seed is kept in this browser; the words are not.
// Keys and signatures are too big for headers, so each request is a signed
// envelope POSTed to /ledger/:kind/pq (see server/internal/handlers/mathswallet/pqWallet.go).

export type TPQKind = "lattice" | "hash";

type TKeys = { publicKey: Uint8Array; secretKey: Uint8Array };

const ALG = {
  lattice: { name: "ML-DSA-44", keygen: (s: Uint8Array) => ml_dsa44.keygen(s), sign: (m: Uint8Array, sk: Uint8Array) => ml_dsa44.sign(m, sk) },
  hash: {
    name: "SLH-DSA-SHA2-128s",
    keygen: (s: Uint8Array) => slh_dsa_sha2_128s.keygen(s),
    sign: (m: Uint8Array, sk: Uint8Array) => slh_dsa_sha2_128s.sign(m, sk),
  },
};

export const pqAlgorithmName = (kind: TPQKind) => ALG[kind].name;

const concat = (a: Uint8Array, b: Uint8Array) => {
  const out = new Uint8Array(a.length + b.length);
  out.set(a);
  out.set(b, a.length);
  return out;
};

export const pqSeedFromWords = (kind: TPQKind, words: string): Uint8Array => {
  const seed = mnemonicToSeedSync(normaliseWords(words));
  return kind === "lattice"
    ? sha256(concat(utf8ToBytes("BHS-MW-lattice"), seed))
    : sha512(concat(utf8ToBytes("BHS-MW-hash"), seed)).slice(0, 48);
};

const storageKey = (kind: TPQKind, userID: string) => `mw-pq-${kind}:${userID}`;
const cache = new Map<string, TKeys>();

const keysFor = (kind: TPQKind, userID: string): TKeys | null => {
  let hex: string | null = null;
  try {
    hex = localStorage.getItem(storageKey(kind, userID));
  } catch {
    return null;
  }
  if (!hex || !/^[0-9a-f]+$/.test(hex)) return null;
  const cached = cache.get(hex);
  if (cached) return cached;
  const keys = ALG[kind].keygen(hexToBytes(hex));
  cache.set(hex, keys);
  return keys;
};

/** Opens the wallet on this device; returns the key ID (SHA-256 of the public key). */
export const openPQWallet = (kind: TPQKind, userID: string, words: string): string => {
  localStorage.setItem(storageKey(kind, userID), bytesToHex(pqSeedFromWords(kind, words)));
  return pqKeyID(kind, userID)!;
};

export const closePQWallet = (kind: TPQKind, userID: string) => {
  try {
    localStorage.removeItem(storageKey(kind, userID));
  } catch {
    /* nothing to close */
  }
};

export const pqKeyID = (kind: TPQKind, userID: string): string | null => {
  const keys = keysFor(kind, userID);
  return keys ? bytesToHex(sha256(keys.publicKey)) : null;
};

export const pqPublicKeySize = (kind: TPQKind, userID: string) => keysFor(kind, userID)?.publicKey.length ?? 0;

/** Every request is one signed envelope. */
export const pqCall =
  (kind: TPQKind, userID: string): TLedgerCall =>
  async (action, _method, path, body) => {
    const keys = keysFor(kind, userID);
    if (!keys) throw new Error("Open the wallet with its words first.");
    const payload = action === "invoice" ? JSON.stringify({ id: path.split("/").pop() }) : (body ?? "");
    const keyID = bytesToHex(sha256(keys.publicKey));
    const time = Math.floor(Date.now() / 1000);
    const sig = ALG[kind].sign(hubMessage(action, keyID, time, payload), keys.secretKey);
    const envelope = JSON.stringify({ action, time, pub: bytesToHex(keys.publicKey), payload, sig: bytesToHex(sig) });
    return mathsWalletAPI.ledgerRequest(kind, "POST", "/pq", envelope);
  };
