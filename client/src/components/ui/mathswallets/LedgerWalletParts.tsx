import React from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { QRCodeSVG } from "qrcode.react";
import { Check, Copy, KeyRound, Zap } from "lucide-react";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import type { TLedgerEntry, TLedgerInvoice, TLedgerView } from "../../../types/mathsWallet";

import { buttonClass, inputClass, short, type TSigner } from "../../../utils/ledgerWallet";

// Parts shared by the Lightning Maths Wallets (Hub, Seed, …).

export const Card: React.FC<{ title: string; children: React.ReactNode }> = ({ title, children }) => (
  <section className="rounded-(--radius) border border-(--border) bg-(--card) p-5 flex flex-col gap-3">
    <h2 className="text-lg font-semibold text-(--card-foreground)">{title}</h2>
    {children}
  </section>
);

export const CopyButton: React.FC<{ text: string; label: string }> = ({ text, label }) => {
  const [copied, setCopied] = React.useState(false);
  return (
    <button
      type="button"
      onClick={async () => {
        try {
          await navigator.clipboard.writeText(text);
          setCopied(true);
          setTimeout(() => setCopied(false), 2000);
        } catch {
          setCopied(false);
        }
      }}
      className="inline-flex items-center gap-1 text-sm text-(--primary) hover:underline"
    >
      {copied ? <Check className="h-4 w-4" /> : <Copy className="h-4 w-4" />}
      {copied ? "Copied" : label}
    </button>
  );
};

export const BalanceCard: React.FC<{ view: TLedgerView; note: React.ReactNode }> = ({ view, note }) => (
  <Card title="Balance">
    <p className="text-3xl font-bold text-(--foreground)">
      {view.account.balanceSats.toLocaleString()} <span className="text-lg font-medium">sats</span>
    </p>
    <div className="flex flex-wrap items-center gap-3 text-sm text-(--muted-foreground)">
      <span>
        Wallet ID: <span className="font-mono">{short(view.account.id)}</span>
      </span>
      <CopyButton text={view.account.id} label="Copy wallet ID" />
    </div>
    <div className="text-xs text-(--muted-foreground)">{note}</div>
  </Card>
);

export const ReceiveCard: React.FC<{ kind: string; capSats: number; sign: TSigner; onPaid: () => void }> = ({
  kind,
  capSats,
  sign,
  onPaid,
}) => {
  const [amount, setAmount] = React.useState("");
  const [invoice, setInvoice] = React.useState<TLedgerInvoice | null>(null);

  const create = useMutation({
    mutationFn: () => {
      const body = JSON.stringify({ amountSats: Number(amount) });
      return mathsWalletAPI.ledgerRequest(kind, "POST", "/receive", body, sign("receive", body));
    },
    onSuccess: (res) => setInvoice(res.data),
  });

  const { data: status } = useQuery({
    queryKey: ["ledgerInvoice", kind, invoice?.id],
    queryFn: () =>
      mathsWalletAPI.ledgerRequest(kind, "GET", `/invoices/${encodeURIComponent(invoice!.id)}`, undefined, sign("invoice", "")),
    enabled: !!invoice && invoice.status === "PENDING",
    refetchInterval: 3000,
  });

  React.useEffect(() => {
    const inv: TLedgerInvoice | undefined = status?.data?.invoice;
    if (!inv || inv.status === "PENDING") return;
    setInvoice(inv);
    if (inv.status === "PAID") onPaid();
  }, [status, onPaid]);

  return (
    <Card title="Receive">
      {!invoice || invoice.status !== "PENDING" ? (
        <form
          className="flex flex-col gap-2"
          onSubmit={(e) => {
            e.preventDefault();
            create.mutate();
          }}
        >
          {invoice?.status === "PAID" && <p className="text-sm text-(--primary)">Received {invoice.amountSats} sats.</p>}
          {invoice?.status === "EXPIRED" && (
            <p className="text-sm text-(--muted-foreground)">That invoice expired. Make a new one.</p>
          )}
          <label className="text-sm text-(--muted-foreground)">
            Amount in sats (up to {capSats.toLocaleString()} in total while testing)
          </label>
          <input
            className={inputClass}
            inputMode="numeric"
            value={amount}
            onChange={(e) => setAmount(e.target.value.replace(/\D/g, ""))}
            placeholder="e.g. 100"
          />
          <button type="submit" className={buttonClass} disabled={!amount || create.isPending}>
            <Zap className="h-4 w-4" /> {create.isPending ? "Making invoice…" : "Make Lightning invoice"}
          </button>
          {create.isError && <p className="text-sm text-(--error)">{create.error.message}</p>}
        </form>
      ) : (
        <div className="flex flex-col items-center gap-3">
          <a href={`lightning:${invoice.paymentRequest}`} className="rounded-xl border border-(--border) bg-white p-3">
            <QRCodeSVG value={invoice.paymentRequest.toUpperCase()} size={200} />
          </a>
          <p className="text-sm text-(--muted-foreground) text-center">
            Pay {invoice.amountSats} sats from Blink or any Lightning wallet.
          </p>
          <CopyButton text={invoice.paymentRequest} label="Copy invoice" />
          <p className="text-xs text-(--muted-foreground) animate-pulse">Waiting for payment…</p>
        </div>
      )}
    </Card>
  );
};

type SendMode = "send" | "transfer";

export const SendCard: React.FC<{
  kind: string;
  sign: TSigner;
  canSign: boolean;
  cantSignNote: string;
  buttonLabel: string;
  onDone: () => void;
  /** Puzzle wallets: the key (puzzle answer) is typed for every send. */
  keyLabel?: string;
}> = ({ kind, sign, canSign, cantSignNote, buttonLabel, onDone, keyLabel }) => {
  const [mode, setMode] = React.useState<SendMode>("send");
  const [key, setKey] = React.useState("");
  const [to, setTo] = React.useState("");
  const [amount, setAmount] = React.useState("");
  const [message, setMessage] = React.useState("");

  const send = useMutation({
    mutationFn: async () => {
      const amountSats = Number(amount);
      const withKey = keyLabel ? { answer: key } : {};
      const body =
        mode === "send"
          ? JSON.stringify({ address: to.trim(), amountSats, ...withKey })
          : JSON.stringify({ toAccountID: to.trim(), amountSats, ...withKey });
      return mathsWalletAPI.ledgerRequest(kind, "POST", `/${mode}`, body, sign(mode, body));
    },
    onSuccess: (res) => {
      setMessage(res.message || (mode === "send" ? `Sent ${amount} sats.` : `Moved ${amount} sats.`));
      setAmount("");
      onDone();
    },
    onError: () => onDone(),
  });

  return (
    <Card title="Send">
      <div className="flex gap-2 text-sm">
        {(["send", "transfer"] as SendMode[]).map((m) => (
          <button
            key={m}
            type="button"
            onClick={() => {
              setMode(m);
              setTo("");
              setMessage("");
            }}
            className={`rounded-full px-3 py-1 border ${
              mode === m ? "border-(--primary) text-(--primary)" : "border-(--border) text-(--muted-foreground)"
            }`}
          >
            {m === "send" ? "To Blink" : "To a Maths Wallet"}
          </button>
        ))}
      </div>
      <form
        className="flex flex-col gap-2"
        onSubmit={(e) => {
          e.preventDefault();
          setMessage("");
          send.mutate();
        }}
      >
        <input
          className={inputClass}
          value={to}
          onChange={(e) => setTo(e.target.value)}
          placeholder={mode === "send" ? "yourname@blink.sv" : "Maths Wallet ID"}
          autoCapitalize="none"
        />
        <input
          className={inputClass}
          inputMode="numeric"
          value={amount}
          onChange={(e) => setAmount(e.target.value.replace(/\D/g, ""))}
          placeholder="Amount in sats"
        />
        {keyLabel && (
          <input
            className={inputClass + " font-mono"}
            value={key}
            onChange={(e) => setKey(e.target.value)}
            placeholder={keyLabel}
            autoCapitalize="none"
            autoComplete="off"
            spellCheck={false}
          />
        )}
        <button
          type="submit"
          className={buttonClass}
          disabled={!canSign || !to || !amount || (!!keyLabel && !key.trim()) || send.isPending}
        >
          <KeyRound className="h-4 w-4" /> {send.isPending ? "Signing and sending…" : buttonLabel}
        </button>
        {!canSign && <p className="text-sm text-(--muted-foreground)">{cantSignNote}</p>}
        {message && <p className="text-sm text-(--primary)">{message}</p>}
        {send.isError && <p className="text-sm text-(--error)">{send.error.message}</p>}
      </form>
    </Card>
  );
};

const ENTRY_LABEL: Record<TLedgerEntry["kind"], string> = {
  RECEIVE: "Received",
  SEND: "Sent",
  TRANSFER_IN: "From a Maths Wallet",
  TRANSFER_OUT: "To a Maths Wallet",
  REVERSAL: "Returned (payment failed)",
  GIFT: "First-crack gift",
};

export const HistoryCard: React.FC<{ entries: TLedgerEntry[] }> = ({ entries }) => (
  <Card title="History">
    {entries.length === 0 && <p className="text-sm text-(--muted-foreground)">Nothing yet.</p>}
    <ul className="flex flex-col divide-y divide-(--border)">
      {entries.map((e) => (
        <li key={e.id} className="py-2 flex items-center justify-between gap-3 text-sm">
          <div className="flex flex-col">
            <span className="text-(--card-foreground)">
              {ENTRY_LABEL[e.kind]}{" "}
              {e.status !== "SETTLED" && (
                <span className="text-xs text-(--muted-foreground)">({e.status.toLowerCase()})</span>
              )}
            </span>
            <span className="text-xs text-(--muted-foreground)">
              {e.counterparty.startsWith("Maths Wallet ")
                ? "Maths Wallet " + short(e.counterparty.slice(13))
                : e.counterparty}{" "}
              · {new Date(e.createdAt).toLocaleString()}
            </span>
          </div>
          <span className={e.amountSats >= 0 ? "text-(--primary) font-medium" : "text-(--card-foreground) font-medium"}>
            {e.amountSats >= 0 ? "+" : ""}
            {e.amountSats.toLocaleString()}
          </span>
        </li>
      ))}
    </ul>
  </Card>
);
