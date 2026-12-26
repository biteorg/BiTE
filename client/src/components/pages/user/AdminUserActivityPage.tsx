import React from "react";
import { Link, useParams } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import {
  AlertTriangle,
  ArrowLeft,
  Award,
  BookOpen,
  Calendar,
  CheckCircle2,
  Crown,
  Eye,
  Gift,
  KeyRound,
  LogIn,
  MousePointerClick,
  Puzzle,
  ScrollText,
  Timer,
  Unlock,
  Wallet,
  Zap,
} from "lucide-react";
import { getUserActivity } from "../../../api/userActivity";
import { StatGrid, type TStatCard } from "../../ui/shared/StatGrid";
import { formatSeconds } from "../../../utils/formatSeconds";
import { addCommasToNumber } from "../../../utils/addCommasToNumber";

type TSummary = {
  id: string;
  name: string;
  email: string;
  role: string;
  createdAt: string;
  siteVisits: number;
  logins: number;
  lastLoginAt: string | null;
  lastVisitAt: string | null;
  secondsOnSite: number;
  secondsMathsWallets: number;
  secondsQuizzes: number;
  secondsChess: number;
  activeDays: number;
  lastSeenAt: string | null;
  quizzesStarted: number;
  quizzesCompleted: number;
  questionsAnswered: number;
  correctAnswers: number;
  secondsAnswering: number;
  certificates: number;
  quizUnlocksPaid: number;
  quizUnlockSatsPaid: number;
  chessRounds: number;
  chessWins: number;
  chessRating: number | null;
  mwFactsAccepted: number;
  mwGuesses: number;
  mwCracks: number;
  mwLinkClicks: number;
  quizRewards: number;
  quizRewardsPaid: number;
  quizRewardsFalselyPaid: number;
  chessRewards: number;
  chessRewardsPaid: number;
  chessRewardsFalselyPaid: number;
  mwPrizesPaid: number;
  mwSatsPaid: number;
  mwPrizesUnpaid: number;
  rewardAddress: string;
  rewardAddressVerified: boolean;
};
type TEvent = { kind: string; at: string; title: string; detail: string };
type TDay = { day: string; seconds: number };

const n = (v: number | null | undefined) => addCommasToNumber(v ?? 0) || "0";
const when = (iso: string | null) => (iso ? new Date(iso).toLocaleString() : "Never");
const icon = (I: React.ElementType) => <I className="text-primary w-5 h-5 text-(--primary)" />;

const EVENT_ICONS: Record<string, React.ElementType> = {
  LOGIN: LogIn,
  VISITS: Eye,
  QUIZ: BookOpen,
  QUIZ_DONE: CheckCircle2,
  CERTIFICATE: Award,
  UNLOCK: Unlock,
  CHESS: Crown,
  REWARD: Gift,
  MW_FACTS: ScrollText,
  MW_GUESS: KeyRound,
  MW_PRIZE: Gift,
  MW_LINK: MousePointerClick,
};

const Section: React.FC<{ title: string; cards: TStatCard[]; children?: React.ReactNode }> = ({
  title,
  cards,
  children,
}) => (
  <section className="flex flex-col gap-3">
    <h2 className="text-lg font-semibold text-(--foreground)">{title}</h2>
    {children}
    <StatGrid cards={cards} />
  </section>
);

const DaysChart: React.FC<{ days: TDay[] }> = ({ days }) => {
  const max = Math.max(60, ...days.map((d) => d.seconds));
  return (
    <div className="rounded-md border border-gray-300 p-4">
      <p className="text-sm text-gray-500 mb-3">Time on site, last 30 days (admin pages not counted)</p>
      <div className="flex items-end gap-[3px] h-28">
        {days.map((d) => (
          <div
            key={d.day}
            title={`${new Date(d.day).toLocaleDateString()}: ${formatSeconds(d.seconds)}`}
            className="flex-1 rounded-t bg-(--primary)"
            style={{ height: `${Math.max(d.seconds > 0 ? 4 : 1, (d.seconds / max) * 100)}%`, opacity: d.seconds > 0 ? 1 : 0.15 }}
          />
        ))}
      </div>
      <div className="flex justify-between text-[10px] text-gray-400 mt-1">
        <span>{days[0] ? new Date(days[0].day).toLocaleDateString() : ""}</span>
        <span>Today</span>
      </div>
    </div>
  );
};

export const AdminUserActivityPage: React.FC = () => {
  const { id = "" } = useParams();
  const { data, isPending, isError, error } = useQuery({
    queryKey: ["admin-user-activity", id],
    queryFn: () => getUserActivity({ userID: id }),
    enabled: !!id,
  });

  const s: TSummary | undefined = data?.data?.summary;
  const days: TDay[] = data?.data?.days ?? [];
  const timeline: TEvent[] = data?.data?.timeline ?? [];

  return (
    <div className="w-full max-w-6xl mx-auto px-2 sm:px-4 md:px-8 py-4 flex flex-col gap-8">
      <Link
        to="/a/users"
        className="inline-flex items-center gap-1 text-sm text-(--muted-foreground) hover:text-(--foreground)"
      >
        <ArrowLeft className="h-4 w-4" /> All users
      </Link>

      {isPending && <p className="text-(--muted-foreground)">Loading activity…</p>}
      {isError && <p className="text-(--error)">{(error as Error).message}</p>}

      {s && (
        <>
          <header className="flex flex-col gap-1">
            <h1 className="text-2xl font-bold text-(--foreground)">{s.name}</h1>
            <p className="text-sm text-(--muted-foreground)">
              {s.email} · {s.role} · joined {new Date(s.createdAt).toLocaleDateString()}
            </p>
            <p className="text-sm text-(--muted-foreground) flex flex-wrap items-center gap-x-4 gap-y-1">
              <span className="inline-flex items-center gap-1">
                <Calendar className="h-3.5 w-3.5" /> Last seen: {when(s.lastSeenAt ?? s.lastVisitAt)}
              </span>
              <span className="inline-flex items-center gap-1">
                <Zap className="h-3.5 w-3.5" />
                {s.rewardAddress ? (
                  <>
                    {s.rewardAddress} {s.rewardAddressVerified ? "(verified)" : "(not verified)"}
                  </>
                ) : (
                  "No Lightning address"
                )}
              </span>
            </p>
          </header>

          <Section
            title="Presence"
            cards={[
              { label: "Time on Site", value: formatSeconds(s.secondsOnSite), hint: `${n(s.activeDays)} active days`, icon: icon(Timer) },
              { label: "Site Visits", value: n(s.siteVisits), hint: `Last: ${when(s.lastVisitAt)}`, icon: icon(Eye) },
              { label: "Logins", value: n(s.logins), hint: `Last: ${when(s.lastLoginAt)}`, icon: icon(LogIn) },
              {
                label: "Time on Quizzes",
                value: formatSeconds(s.secondsQuizzes),
                hint: `Chess puzzles: ${formatSeconds(s.secondsChess)}`,
                icon: icon(Timer),
              },
            ]}
          >
            <DaysChart days={days} />
          </Section>

          <Section
            title="Quizzes & Chess"
            cards={[
              { label: "Quizzes", value: n(s.quizzesStarted), hint: `${n(s.quizzesCompleted)} completed`, icon: icon(BookOpen) },
              {
                label: "Questions Answered",
                value: n(s.questionsAnswered),
                hint: `${n(s.correctAnswers)} correct`,
                icon: icon(CheckCircle2),
              },
              { label: "Time Answering", value: formatSeconds(s.secondsAnswering), icon: icon(Timer) },
              { label: "Certificates", value: n(s.certificates), icon: icon(Award) },
              {
                label: "Paid Quiz Unlocks",
                value: n(s.quizUnlocksPaid),
                hint: `${n(s.quizUnlockSatsPaid)} sats`,
                icon: icon(Unlock),
              },
              {
                label: "Chess Puzzles",
                value: n(s.chessRounds),
                hint: `${n(s.chessWins)} won${s.chessRating ? ` · rating ${s.chessRating}` : ""}`,
                icon: icon(Puzzle),
              },
            ]}
          />

          <Section
            title="Maths Wallets"
            cards={[
              { label: "Maths Facts Accepted", value: n(s.mwFactsAccepted), icon: icon(ScrollText) },
              { label: "Wallet Guesses", value: n(s.mwGuesses), hint: `${n(s.mwCracks)} cracked`, icon: icon(KeyRound) },
              { label: "Learning-link Clicks", value: n(s.mwLinkClicks), icon: icon(MousePointerClick) },
              { label: "Time in Maths Wallets", value: formatSeconds(s.secondsMathsWallets), icon: icon(Wallet) },
            ]}
          />

          <Section
            title="Rewards"
            cards={[
              {
                label: "Quiz Rewards",
                value: n(s.quizRewards),
                hint: `${n(s.quizRewardsPaid)} actually paid`,
                icon: icon(Gift),
              },
              {
                label: "Chess Rewards",
                value: n(s.chessRewards),
                hint: `${n(s.chessRewardsPaid)} actually paid`,
                icon: icon(Gift),
              },
              {
                label: "Maths Wallets Prizes",
                value: `${n(s.mwSatsPaid)} sats`,
                hint: `${n(s.mwPrizesPaid)} paid · ${n(s.mwPrizesUnpaid)} unpaid`,
                icon: icon(Gift),
              },
            ]}
          >
            {s.quizRewardsFalselyPaid + s.chessRewardsFalselyPaid > 0 && (
              <p className="flex items-start gap-2 rounded-md bg-(--error)/10 px-3 py-2 text-sm text-(--error)">
                <AlertTriangle className="h-4 w-4 mt-0.5 shrink-0" />
                {s.quizRewardsFalselyPaid + s.chessRewardsFalselyPaid} earlier reward(s) were recorded as paid but Blink
                refused them ({n(s.quizRewardsFalselyPaid)} quiz, {n(s.chessRewardsFalselyPaid)} chess).
              </p>
            )}
          </Section>

          <section className="flex flex-col gap-3">
            <h2 className="text-lg font-semibold text-(--foreground)">Recent activity</h2>
            {timeline.length === 0 ? (
              <p className="text-sm text-(--muted-foreground)">No activity yet.</p>
            ) : (
              <ol className="flex flex-col divide-y divide-gray-200 rounded-md border border-gray-300">
                {timeline.map((e, i) => {
                  const I = EVENT_ICONS[e.kind] ?? Eye;
                  return (
                    <li key={`${e.kind}-${e.at}-${i}`} className="flex items-start gap-3 px-4 py-3">
                      <span className="mt-0.5 rounded-md bg-(--primary)/15 p-1.5">
                        <I className="h-4 w-4 text-(--primary)" />
                      </span>
                      <div className="flex-1 min-w-0">
                        <p className="text-sm font-medium text-gray-800">{e.title}</p>
                        {e.detail && <p className="text-xs text-gray-500 break-words">{e.detail}</p>}
                      </div>
                      <span className="text-xs text-gray-400 whitespace-nowrap">{new Date(e.at).toLocaleString()}</span>
                    </li>
                  );
                })}
              </ol>
            )}
          </section>
        </>
      )}
    </div>
  );
};
