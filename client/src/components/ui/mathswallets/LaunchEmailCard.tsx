import React from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Mail, Send } from "lucide-react";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import { useAuthStore } from "../../../stores/auth";

type TLaunchStatus = {
  accounts: number;
  optedIn: number;
  sent: number;
  remaining: number;
  sentLast24h: number;
  dailyCap: number;
  allowance: number;
  nextBatchAt: string | null;
  from: string;
  subject: string;
  job: { running: boolean; sent: number; toSend: number; lastError: string };
};

/**
 * The Maths Wallets launch email: a test to yourself first, then batches
 * that fit Resend's daily limit. The server never sends anyone a second copy.
 */
export const LaunchEmailCard: React.FC = () => {
  const qc = useQueryClient();
  const me = useAuthStore((s) => s.auth.user);
  const [testTo, setTestTo] = React.useState(me?.email ?? "");

  const { data, isPending, isError, error } = useQuery({
    queryKey: ["mathswallet-launch-email"],
    queryFn: () => mathsWalletAPI.adminGetLaunchEmail(),
    refetchInterval: (q) =>
      (q.state.data as { data?: TLaunchStatus } | undefined)?.data?.job.running ? 2000 : false,
  });
  const st: TLaunchStatus | undefined = data?.data;

  const test = useMutation({
    mutationFn: () => mathsWalletAPI.adminSendLaunchTest(testTo.trim(), me?.name ?? ""),
  });
  const batch = useMutation({
    mutationFn: () => mathsWalletAPI.adminSendLaunchBatch(),
    onSettled: () => qc.invalidateQueries({ queryKey: ["mathswallet-launch-email"] }),
  });

  const box = "rounded-(--radius) border border-(--border) p-4 mb-8";
  if (isPending) return <div className={box}>Loading launch email…</div>;
  if (isError || !st) return <div className={box}>{(error as Error)?.message ?? "Couldn't load."}</div>;

  const nextBatch = Math.min(st.allowance, st.remaining);
  const startBatch = () => {
    const typed = window.prompt(
      `This emails ${nextBatch} people now, one a second.\n\nType SEND to go ahead.`,
    );
    if (typed === "SEND") batch.mutate();
  };

  return (
    <div className={box}>
      <h2 className="flex items-center gap-2 text-xl font-semibold text-(--foreground)">
        <Mail className="h-5 w-5" /> Launch email
      </h2>
      <p className="mt-1 text-sm text-(--muted-foreground)">
        From <strong>{st.from}</strong>, replies to support@bitcoinhighschool.com. Subject: “{st.subject}”
      </p>

      <div className="mt-4 grid grid-cols-2 sm:grid-cols-4 gap-3 text-sm">
        <div>
          <p className="text-(--muted-foreground)">Player accounts</p>
          <p className="text-lg font-semibold">{st.accounts}</p>
          <p className="text-xs text-(--muted-foreground)">{st.optedIn} ticked the newsletter box</p>
        </div>
        <div>
          <p className="text-(--muted-foreground)">Sent</p>
          <p className="text-lg font-semibold">{st.sent}</p>
        </div>
        <div>
          <p className="text-(--muted-foreground)">Still to send</p>
          <p className="text-lg font-semibold">{st.remaining}</p>
        </div>
        <div>
          <p className="text-(--muted-foreground)">Last 24 hours</p>
          <p className="text-lg font-semibold">
            {st.sentLast24h} / {st.dailyCap}
          </p>
          <p className="text-xs text-(--muted-foreground)">Resend free plan: 100 a day in all</p>
        </div>
      </div>

      <div className="mt-4 rounded-md bg-(--muted) p-3 text-sm">
        <p className="font-medium">Before sending to players:</p>
        <ul className="list-disc pl-5 text-(--muted-foreground)">
          <li>The maths-wallets flag is open to everyone (100%, no email condition).</li>
          <li>BiTE’s Blink wallet holds enough for prizes: up to 7,000 sats.</li>
        </ul>
      </div>

      <div className="mt-4 flex flex-wrap items-end gap-2">
        <label className="text-sm">
          <span className="block text-(--muted-foreground)">Test email to</span>
          <input
            type="email"
            value={testTo}
            onChange={(e) => setTestTo(e.target.value)}
            className="rounded-md border border-(--border) px-2 py-1.5 text-sm bg-transparent"
          />
        </label>
        <button
          type="button"
          disabled={test.isPending || !testTo.trim()}
          onClick={() => test.mutate()}
          className="rounded-md border border-(--border) px-3 py-1.5 text-sm hover:bg-(--muted) disabled:opacity-60"
        >
          {test.isPending ? "Sending…" : "Send test"}
        </button>
        {test.isSuccess && <span className="text-sm text-green-700">Test sent. Check that inbox.</span>}
        {test.isError && <span className="text-sm text-(--error)">{(test.error as Error).message}</span>}
      </div>

      <div className="mt-4 flex flex-wrap items-center gap-3">
        <button
          type="button"
          disabled={st.job.running || batch.isPending || nextBatch === 0}
          onClick={startBatch}
          className="inline-flex items-center gap-2 rounded-md bg-(--primary) px-4 py-2 text-sm font-medium
            text-(--primary-foreground) hover:bg-(--primary-hover) disabled:opacity-60"
        >
          <Send className="h-4 w-4" />
          {st.remaining === 0 ? "Everyone has it" : `Send next batch (${nextBatch})`}
        </button>
        {st.job.running && (
          <span className="text-sm">
            Sending… {st.job.sent} of {st.job.toSend}
          </span>
        )}
        {!st.job.running && st.remaining > 0 && st.allowance === 0 && st.nextBatchAt && (
          <span className="text-sm text-(--muted-foreground)">
            Today’s limit reached. Next batch from {new Date(st.nextBatchAt).toLocaleString()}.
          </span>
        )}
        {batch.isError && <span className="text-sm text-(--error)">{(batch.error as Error).message}</span>}
      </div>
      {st.job.lastError && <p className="mt-2 text-sm text-(--error)">{st.job.lastError}</p>}
    </div>
  );
};
