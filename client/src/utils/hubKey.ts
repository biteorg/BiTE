import { schnorr } from "@noble/curves/secp256k1.js";
import { sha256 } from "@noble/hashes/sha2.js";
import { bytesToHex, hexToBytes, utf8ToBytes } from "@noble/hashes/utils.js";

// The Hub wallet's key: a secp256k1 secret made in this browser (or phone)
// that never leaves it. Only the public key is sent to BitcoinHighSchool.com.
// Every send is approved by a BIP-340 Schnorr signature over
// SHA-256("BHS-MW-v1|action|accountID|unixTime|hex(SHA-256(body)))") —
// the server builds the same message (server/internal/pkg/hubsig).

const storageKey = (userID: string) => `mw-hub-key:${userID}`;

const readSecret = (userID: string): Uint8Array | null => {
  try {
    const hex = localStorage.getItem(storageKey(userID));
    return hex && /^[0-9a-f]{64}$/.test(hex) ? hexToBytes(hex) : null;
  } catch {
    return null;
  }
};

/** This browser's public key for the user, or null if it has none yet. */
export const hubPublicKey = (userID: string): string | null => {
  const secret = readSecret(userID);
  return secret ? bytesToHex(schnorr.getPublicKey(secret)) : null;
};

/** Makes and stores a new key for this browser, returning its public key. */
export const createHubKey = (userID: string): string => {
  const secret = schnorr.utils.randomSecretKey();
  localStorage.setItem(storageKey(userID), bytesToHex(secret));
  return bytesToHex(schnorr.getPublicKey(secret));
};

export const hubMessage = (action: string, accountID: string, unixTime: number, body: string) =>
  sha256(utf8ToBytes(`BHS-MW-v1|${action}|${accountID}|${unixTime}|${bytesToHex(sha256(utf8ToBytes(body)))}`));

/** Headers that approve exactly this action and body. */
export const signHubRequest = (userID: string, action: string, accountID: string, body: string) => {
  const secret = readSecret(userID);
  if (!secret) throw new Error("This browser has no wallet key. Link it first.");
  const time = Math.floor(Date.now() / 1000);
  const sig = schnorr.sign(hubMessage(action, accountID, time, body), secret);
  return {
    "X-MW-Key": bytesToHex(schnorr.getPublicKey(secret)),
    "X-MW-Time": String(time),
    "X-MW-Sig": bytesToHex(sig),
  };
};
