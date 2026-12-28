import React from "react";
import { Link } from "react-router-dom";
import { useFeatureFlagEnabled } from "@posthog/react";
import { Lock, LockOpen, ShieldCheck, Atom, Zap, Link2, Sprout, Grid3x3, Network } from "lucide-react";
import { PageNotFound } from "../common/PageNotFound";
import { MathsWikiList } from "../../ui/mathswallets/MathsWikiList";
import { MathsWalletList } from "../../ui/mathswallets/MathsWalletList";

type TWalletTier = {
  level: number;
  name: string;
  summary: string;
  maths: string;
  icon: React.ReactNode;
};

const TIERS: TWalletTier[] = [
  {
    level: 1,
    name: "Dangerously Simple",
    summary:
      "Wallets 'protected' by schemes so weak you can break them on paper.",
    maths: "Caesar ciphers, Pythagoras, polynomial chains",
    icon: <LockOpen className="h-6 w-6" />,
  },
  {
    level: 2,
    name: "Somewhat Practical",
    summary:
      "Tools that once guarded real money, then were broken or retired.",
    maths: "Historical ciphers and hashes, each with its story",
    icon: <Lock className="h-6 w-6" />,
  },
  {
    level: 3,
    name: "Current Standard",
    summary: "Built the way mainstream open-source Bitcoin wallets are built.",
    maths: "Elliptic curves, SHA-256, BIP-39 seed words",
    icon: <ShieldCheck className="h-6 w-6" />,
  },
  {
    level: 4,
    name: "Future Standard?",
    summary: "Experiments with post-quantum and newly discovered mathematics.",
    maths: "Lattices, hash-based signatures and beyond",
    icon: <Atom className="h-6 w-6" />,
  },
];

export const MathsWalletsPage: React.FC = () => {
  const flagEnabled = useFeatureFlagEnabled("maths-wallets");

  if (flagEnabled === undefined) return null;
  if (!flagEnabled) return <PageNotFound />;

  return (
    <div className="w-full max-w-5xl mx-auto px-2 sm:px-4 py-4">
      <h1 className="text-2xl font-bold text-(--foreground) mb-2">
        Maths Wallets
      </h1>
      <p className="text-(--muted-foreground) mb-6 max-w-2xl">
        Learn mathematics the way a security analyst does: explore Bitcoin
        wallets built on maths of every strength, from schoolbook tricks to
        tomorrow&apos;s cryptography, and see which ones you can crack.
      </p>

      <h2 className="text-xl font-semibold text-(--foreground) mb-3">Lightning wallets</h2>
      <div className="mb-10 flex flex-col gap-3">
        <MathsWalletList />
        <Link
          to="/u/maths-wallets/hub"
          className="rounded-(--radius) border border-(--border) bg-(--card) p-5 flex items-center gap-4
           hover:border-(--primary) transition-colors"
        >
          <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-md bg-(--primary)/10 text-(--primary)">
            <Zap className="h-6 w-6" />
          </span>
          <div className="flex flex-col">
            <span className="text-xs uppercase tracking-wide text-(--muted-foreground)">
              Level 3 · Current Standard · Testing
            </span>
            <span className="text-lg font-semibold text-(--card-foreground)">Hub wallet</span>
            <span className="text-sm text-(--muted-foreground)">
              Receive from Blink, send to Blink or another Maths Wallet. Each payment is signed by a key on your
              device.
            </span>
          </div>
        </Link>
        <Link
          to="/u/maths-wallets/seed"
          className="rounded-(--radius) border border-(--border) bg-(--card) p-5 flex items-center gap-4
           hover:border-(--primary) transition-colors"
        >
          <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-md bg-(--primary)/10 text-(--primary)">
            <Sprout className="h-6 w-6" />
          </span>
          <div className="flex flex-col">
            <span className="text-xs uppercase tracking-wide text-(--muted-foreground)">
              Level 3 · Current Standard · Testing
            </span>
            <span className="text-lg font-semibold text-(--card-foreground)">Seed wallet</span>
            <span className="text-sm text-(--muted-foreground)">
              12 words are the wallet. Open it on any device with the same words, like Phoenix.
            </span>
          </div>
        </Link>
        <Link
          to="/u/maths-wallets/lattice"
          className="rounded-(--radius) border border-(--border) bg-(--card) p-5 flex items-center gap-4
           hover:border-(--primary) transition-colors"
        >
          <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-md bg-(--primary)/10 text-(--primary)">
            <Grid3x3 className="h-6 w-6" />
          </span>
          <div className="flex flex-col">
            <span className="text-xs uppercase tracking-wide text-(--muted-foreground)">
              Level 4 · Future Standard? · Testing
            </span>
            <span className="text-lg font-semibold text-(--card-foreground)">Lattice wallet</span>
            <span className="text-sm text-(--muted-foreground)">Hypothetical post-quantum: 12 words grow an ML-DSA (lattice) key, NIST FIPS 204.</span>
          </div>
        </Link>
        <Link
          to="/u/maths-wallets/hash"
          className="rounded-(--radius) border border-(--border) bg-(--card) p-5 flex items-center gap-4
           hover:border-(--primary) transition-colors"
        >
          <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-md bg-(--primary)/10 text-(--primary)">
            <Network className="h-6 w-6" />
          </span>
          <div className="flex flex-col">
            <span className="text-xs uppercase tracking-wide text-(--muted-foreground)">
              Level 4 · Future Standard? · Testing
            </span>
            <span className="text-lg font-semibold text-(--card-foreground)">Hash wallet</span>
            <span className="text-sm text-(--muted-foreground)">Hypothetical post-quantum: 12 words grow an SLH-DSA key built only from hashes, NIST FIPS 205.</span>
          </div>
        </Link>
        <div
          className="rounded-(--radius) border border-dashed border-(--border) p-4 flex items-center gap-3
           text-(--muted-foreground)"
        >
          <Link2 className="h-5 w-5 shrink-0" />
          <span className="text-sm font-medium">Onchain versions coming soon</span>
        </div>
      </div>

      <h2 className="text-xl font-semibold text-(--foreground) mb-3">The four levels</h2>
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
        {TIERS.map((tier) => (
          <div
            key={tier.level}
            className="rounded-(--radius) border border-(--border) bg-(--card)
             p-5 flex flex-col gap-3"
          >
            <div className="flex items-center gap-3">
              <span
                className="flex h-10 w-10 items-center justify-center
                 rounded-md bg-(--primary)/10 text-(--primary)"
              >
                {tier.icon}
              </span>
              <div>
                <p className="text-xs uppercase tracking-wide text-(--muted-foreground)">
                  Level {tier.level}
                </p>
                <h2 className="text-lg font-semibold text-(--card-foreground)">
                  {tier.name}
                </h2>
              </div>
            </div>
            <p className="text-sm text-(--card-foreground)">{tier.summary}</p>
            <p className="text-sm text-(--muted-foreground)">
              <span className="font-medium">Maths:</span> {tier.maths}
            </p>
          </div>
        ))}
      </div>

      <h2 className="text-xl font-semibold text-(--foreground) mt-10 mb-3">
        Maths Wiki
      </h2>
      <p className="text-(--muted-foreground) mb-4 max-w-2xl">
        The mathematics behind every wallet, from the foundations up. Each page
        shows what it builds on and what it leads to.
      </p>
      <MathsWikiList />
    </div>
  );
};
