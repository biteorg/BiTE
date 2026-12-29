import { useLocation } from "react-router-dom";
import { Capacitor } from "@capacitor/core";

/**
 * Each Android Maths Wallet app opens one wallet at /app/<wallet> on
 * BitcoinHighSchool.com: the same pages as /u/maths-wallets/<wallet>, but
 * without the site's menus. Links inside the wallet pages stay inside
 * whichever of the two the player is in.
 */
export const APP_BASE = "/app";
export const SITE_BASE = "/u/maths-wallets";
const APP_HOME_KEY = "mw-app-home";

export const isWalletAppPath = (pathname: string) => pathname === APP_BASE || pathname.startsWith(APP_BASE + "/");

/** "/app" inside a wallet app, "/u/maths-wallets" on the website. */
export function useWalletBase(): string {
  const { pathname } = useLocation();
  return isWalletAppPath(pathname) ? APP_BASE : SITE_BASE;
}

/** Keeps a site link inside the wallet app when the player is in one. */
export function walletHref(href: string, base: string): string {
  if (base === APP_BASE && (href === SITE_BASE || href.startsWith(SITE_BASE + "/"))) {
    return APP_BASE + href.slice(SITE_BASE.length);
  }
  return href;
}

/** True inside an installed Android app (not a web browser). */
export const isNativeApp = (): boolean => {
  try {
    return Capacitor.isNativePlatform();
  } catch {
    return false;
  }
};

export const isAndroidBrowser = (): boolean =>
  typeof navigator !== "undefined" && /android/i.test(navigator.userAgent) && !isNativeApp();

/** Inside an app, remember which wallet it opens, so signing in returns there. */
export function rememberAppHome(path: string) {
  if (!isNativeApp()) return;
  try {
    localStorage.setItem(APP_HOME_KEY, path);
  } catch {
    /* storage unavailable: signing in goes to the dashboard instead */
  }
}

/** Where to go after signing in: ?next=/app/..., or this app's wallet. */
export function appReturnPath(search: string): string | null {
  const next = new URLSearchParams(search).get("next");
  if (next && isWalletAppPath(next) && !next.startsWith("//")) return next;
  if (!isNativeApp()) return null;
  try {
    const home = localStorage.getItem(APP_HOME_KEY);
    return home && isWalletAppPath(home) ? home : null;
  } catch {
    return null;
  }
}

const APP_ID_PREFIX = "com.bitcoinhighschool.mathswallets.";
const LIGHTNING = new Set(["hub", "seed", "lattice", "hash"]);

/** The wallet page an installed Maths Wallet app opens, from its app ID. */
export const walletPathForAppId = (appId: string): string | null => {
  if (!appId.startsWith(APP_ID_PREFIX)) return null;
  const name = appId.slice(APP_ID_PREFIX.length);
  if (!/^[a-z0-9]+$/.test(name)) return null;
  return LIGHTNING.has(name) ? `/app/${name}` : `/app/puzzle/${name}`;
};
