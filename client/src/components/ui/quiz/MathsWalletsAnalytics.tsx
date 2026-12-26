import React from "react";
import { useQuery } from "@tanstack/react-query";
import {
  BookOpen,
  CheckCircle2,
  ExternalLink,
  Gift,
  Hourglass,
  KeyRound,
  LockOpen,
  MousePointerClick,
  ScrollText,
  Timer,
  Users,
  Wallet,
} from "lucide-react";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import { addCommasToNumber } from "../../../utils/addCommasToNumber";
import { StatGrid, type TStatCard } from "../shared/StatGrid";
import { formatSeconds } from "../../../utils/formatSeconds";

type TStats = {
  wallets: number;
  walletsActive: number;
  walletsCracked: number;
  walletsPaused: number;
  satsInWallets: number;
  players: number;
  factsAccepted: number;
  attempts: number;
  correctAttempts: number;
  crackers: number;
  prizesPaid: number;
  satsPaid: number;
  prizesUnpaid: number;
  satsUnpaid: number;
  wikiPages: number;
  infoPages: number;
  factsPages: number;
  linkClicks: number;
  linkClicks30d: number;
  linkClickers: number;
};

const n = (v: number | undefined) => addCommasToNumber(v ?? 0) || "0";

/** Maths Wallets section of the admin dashboard, kept separate from Quizzes. */
export const MathsWalletsAnalytics: React.FC = () => {
  const { data, isPending, isError, error } = useQuery({
    queryKey: ["mathswallet-admin-analytics"],
    queryFn: () => mathsWalletAPI.adminGetAnalytics(),
  });

  const icon = (I: React.ElementType) => <I className="text-primary w-5 h-5 text-(--primary)" />;
  const s: Partial<TStats> = data?.data?.stats ?? {};
  const topLinks: { href: string; clicks: number }[] = data?.data?.topLinks ?? [];
  const seconds: number = data?.data?.secondsSpent ?? 0;

  const cards: TStatCard[] = [
    {
      label: "Wallets",
      value: n(s.wallets),
      hint: `${n(s.walletsActive)} open · ${n(s.walletsCracked)} cracked · ${n(s.walletsPaused)} paused`,
      icon: icon(Wallet),
    },
    { label: "Sats in Open Wallets", value: n(s.satsInWallets), icon: icon(KeyRound) },
    { label: "Players", value: n(s.players), hint: `${n(s.factsAccepted)} maths-facts pages accepted`, icon: icon(Users) },
    {
      label: "Guesses",
      value: n(s.attempts),
      hint: `${n(s.correctAttempts)} correct`,
      icon: icon(CheckCircle2),
    },
    { label: "Crackers", value: n(s.crackers), icon: icon(LockOpen) },
    { label: "Prizes Paid", value: `${n(s.satsPaid)} sats`, hint: `${n(s.prizesPaid)} prizes`, icon: icon(Gift) },
    {
      label: "Prizes Unpaid",
      value: `${n(s.satsUnpaid)} sats`,
      hint: `${n(s.prizesUnpaid)} on hold, failed or sending`,
      icon: icon(Hourglass),
    },
    { label: "Time in Maths Wallets", value: formatSeconds(seconds), icon: icon(Timer) },
    {
      label: "Wiki Pages",
      value: n(s.wikiPages),
      hint: `${n(s.infoPages)} wallet info · ${n(s.factsPages)} maths facts`,
      icon: icon(BookOpen),
    },
    {
      label: "Learning-link Clicks",
      value: n(s.linkClicks),
      hint: `${n(s.linkClicks30d)} in the last 30 days`,
      icon: icon(MousePointerClick),
    },
    { label: "People Who Clicked Links", value: n(s.linkClickers), icon: icon(ScrollText) },
  ];

  return (
    <section className="flex flex-col gap-3">
      <div>
        <h2 className="text-lg font-semibold text-(--foreground)">Maths Wallets</h2>
        <p className="text-xs text-(--muted-foreground)">
          Kept separate from Quizzes. Link clicks count outside learning links in wiki, info and facts pages.
        </p>
      </div>
      {isPending && <p className="text-sm text-(--muted-foreground)">Loading…</p>}
      {isError && <p className="text-sm text-(--error)">{(error as Error).message}</p>}
      {!isPending && !isError && (
        <>
          <StatGrid cards={cards} />
          <div className="rounded-md border border-gray-300 p-4">
            <p className="text-sm text-gray-500 mb-2">Most-clicked learning links</p>
            {topLinks.length === 0 ? (
              <p className="text-sm text-(--muted-foreground)">No clicks yet.</p>
            ) : (
              <ol className="flex flex-col gap-1 text-sm">
                {topLinks.map((l) => (
                  <li key={l.href} className="flex items-center justify-between gap-3">
                    <a
                      href={l.href}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="inline-flex items-center gap-1 text-(--primary) hover:underline truncate"
                    >
                      <ExternalLink className="h-3 w-3 shrink-0" />
                      <span className="truncate">{l.href}</span>
                    </a>
                    <span className="font-semibold shrink-0">{addCommasToNumber(l.clicks)}</span>
                  </li>
                ))}
              </ol>
            )}
          </div>
        </>
      )}
    </section>
  );
};
