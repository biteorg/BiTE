import React from "react";
import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { Zap, Link2, LockOpen, Lock, Pause } from "lucide-react";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import {
  MATHS_LEVEL_NAMES,
  type TMathsWallet,
} from "../../../types/mathsWallet";

export const WalletStatusChip: React.FC<{ wallet: TMathsWallet }> = ({ wallet }) => {
  const map = {
    ACTIVE: { text: "Open to crack", icon: <Lock className="h-3 w-3" />, cls: "bg-(--primary)/10 text-(--primary)" },
    CRACKED: { text: "Cracked", icon: <LockOpen className="h-3 w-3" />, cls: "bg-(--muted) text-(--muted-foreground)" },
    PAUSED: { text: "Closed for now", icon: <Pause className="h-3 w-3" />, cls: "bg-(--muted) text-(--muted-foreground)" },
  }[wallet.status];
  return (
    <span className={`inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs font-medium ${map.cls}`}>
      {map.icon} {wallet.crackedByMe ? "Cracked by you!" : map.text}
    </span>
  );
};

export const NetworkChip: React.FC<{ network: TMathsWallet["network"] }> = ({ network }) => (
  <span className="inline-flex items-center gap-1 rounded-full border border-(--border) px-2.5 py-0.5 text-xs">
    {network === "LIGHTNING" ? <Zap className="h-3 w-3" /> : <Link2 className="h-3 w-3" />}
    {network === "LIGHTNING" ? "Lightning" : "Main chain"}
  </span>
);

/** Playable wallets as cards. */
export const MathsWalletList: React.FC = () => {
  const { data, isPending, isError } = useQuery({
    queryKey: ["mathswallet-wallets"],
    queryFn: () => mathsWalletAPI.getWallets(),
  });

  if (isPending) return <p className="text-sm text-(--muted-foreground)">Loading wallets…</p>;
  if (isError) return <p className="text-sm text-(--muted-foreground)">Wallets unavailable right now.</p>;

  const wallets: TMathsWallet[] = data?.data ?? [];
  if (wallets.length === 0) {
    return <p className="text-sm text-(--muted-foreground)">The first wallets are being funded. Check back soon.</p>;
  }

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      {wallets.map((w) => (
        <Link
          key={w.slug}
          to={`/u/maths-wallets/w/${w.slug}`}
          className="rounded-(--radius) border border-(--border) bg-(--card) p-4 flex flex-col gap-2
           hover:border-(--primary) transition-colors"
        >
          <p className="text-xs uppercase tracking-wide text-(--muted-foreground)">
            Level {w.level} · {MATHS_LEVEL_NAMES[w.level]}
          </p>
          <h3 className="text-lg font-semibold text-(--card-foreground)">{w.title}</h3>
          <p className="font-mono text-sm text-(--muted-foreground) truncate">{w.clue}</p>
          <div className="flex flex-wrap items-center gap-2 mt-1">
            <WalletStatusChip wallet={w} />
            <NetworkChip network={w.network} />
            {w.status === "ACTIVE" && (
              <span className="text-sm font-semibold text-(--primary)">{w.balanceSats} sats</span>
            )}
          </div>
        </Link>
      ))}
    </div>
  );
};
