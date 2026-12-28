import { generateMnemonic, mnemonicToSeedSync, validateMnemonic } from "@scure/bip39";
import { wordlist } from "@scure/bip39/wordlists/english.js";
import { HDKey } from "@scure/bip32";
import { schnorr } from "@noble/curves/secp256k1.js";
import { bytesToHex, hexToBytes } from "@noble/hashes/utils.js";
import { hubMessage } from "./hubKey";

// The Seed wallet (Phoenix model): 12 BIP-39 words are the wallet.
//   words --PBKDF2-HMAC-SHA512--> 512-bit seed --BIP-32--> key at m/1213'/0'/0'
// The path is BitcoinHighSchool.com's own, so these words never make the same
// key as a real Bitcoin wallet's usual paths. The words stay in this browser;
// the server sees only the public key and signatures.

export const SEED_PATH = "m/1213'/0'/0'";

export const normaliseWords = (words: string) => words.trim().toLowerCase().split(/\s+/).join(" ");

export const newSeedWords = () => generateMnemonic(wordlist, 128);

export const wordsAreValid = (words: string) => validateMnemonic(normaliseWords(words), wordlist);

export const secretFromWords = (words: string): Uint8Array => {
  const key = HDKey.fromMasterSeed(mnemonicToSeedSync(normaliseWords(words))).derive(SEED_PATH);
  if (!key.privateKey) throw new Error("Couldn't make a key from these words.");
  return key.privateKey;
};

const storageKey = (userID: string) => `mw-seed-key:${userID}`;

/** Keeps the derived secret (not the words) so the wallet stays open here. */
export const openSeedWallet = (userID: string, words: string): string => {
  const secret = secretFromWords(words);
  localStorage.setItem(storageKey(userID), bytesToHex(secret));
  return bytesToHex(schnorr.getPublicKey(secret));
};

export const closeSeedWallet = (userID: string) => {
  try {
    localStorage.removeItem(storageKey(userID));
  } catch {
    /* nothing to close */
  }
};

const readSecret = (userID: string): Uint8Array | null => {
  try {
    const hex = localStorage.getItem(storageKey(userID));
    return hex && /^[0-9a-f]{64}$/.test(hex) ? hexToBytes(hex) : null;
  } catch {
    return null;
  }
};

export const seedPublicKey = (userID: string): string | null => {
  const secret = readSecret(userID);
  return secret ? bytesToHex(schnorr.getPublicKey(secret)) : null;
};

/** Headers for a seed-wallet request; the key itself names the wallet. */
export const signSeedRequest = (userID: string, action: string, body: string) => {
  const secret = readSecret(userID);
  if (!secret) throw new Error("Open the wallet with its words first.");
  const pub = bytesToHex(schnorr.getPublicKey(secret));
  const time = Math.floor(Date.now() / 1000);
  return {
    "X-MW-Key": pub,
    "X-MW-Time": String(time),
    "X-MW-Sig": bytesToHex(schnorr.sign(hubMessage(action, pub, time, body), secret)),
  };
};
