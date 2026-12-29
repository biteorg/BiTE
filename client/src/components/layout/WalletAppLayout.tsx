import React from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { LogOut } from "lucide-react";
import { useAuthStore } from "../../stores/auth";
import { rememberAppHome } from "../../utils/walletApp";

/** The frame of an Android wallet app: one wallet, no site menus. */
export const WalletAppLayout: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const clearAuth = useAuthStore((s) => s.clearAuth);
  const email = useAuthStore((s) => s.auth.user?.email);

  // The first /app page an app shows is its wallet (wiki pages come later).
  React.useEffect(() => {
    if (!pathname.startsWith("/app/wiki/")) rememberAppHome(pathname);
  }, [pathname]);

  return (
    <div className="min-h-screen flex flex-col">
      <header className="flex items-center justify-between gap-2 border-b border-(--border) px-3 py-2">
        <p className="text-sm font-semibold text-(--foreground)">
          Maths Wallets <span className="font-normal text-(--muted-foreground)">· BitcoinHighSchool.com</span>
        </p>
        <button
          type="button"
          className="inline-flex items-center gap-1 rounded-md border border-(--border) px-2 py-1 text-xs text-(--muted-foreground) hover:bg-(--muted)"
          title={email ? `Signed in as ${email}` : undefined}
          onClick={() => {
            clearAuth();
            navigate("/auth/signin", { replace: true });
          }}
        >
          <LogOut className="h-3.5 w-3.5" /> Sign out
        </button>
      </header>
      <main className="flex-1">{children}</main>
    </div>
  );
};
