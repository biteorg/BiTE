import React from "react";
import { Link } from "react-router-dom";
import { useFeatureFlagEnabled } from "@posthog/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { QRCodeSVG } from "qrcode.react";
import { ArrowLeft, Check, Copy, KeyRound, Loader2, ShieldCheck, Zap } from "lucide-react";
import { PageNotFound } from "../common/PageNotFound";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import { useAuthStore } from "../../../stores/auth";
import { createHubKey, hubPublicKey, signHubRequest } from "../../../utils/hubKey";
import type { TLedgerEntry, TLedgerInvoice, TLedgerView } from "../../../types/mathsWallet";

const KIND = "hub";

const ENTRY_LABEL: Record<TLedgerEntry["kind"], string> = {
  RECEIVE: "Received",
  SEND: "Sent",
  TRANSFER_IN: "From a Maths Wallet",
  TRANSFER_OUT: "To a Maths Wallet",
  REVERSAL: "Returned (payment failed)",
};

const short = (s: string) => (s.length > 16 ? `${s.slice(0, 8)}…${s.slice(-6)}` : s);

const Card: React.FC<{ title: string; children: React.ReactNode }> = ({ title, children }) => (
  <section className="rounded-(--radius) border border-(--border) bg-(--card) p-5 flex flex-col gap-3">
    <h2 className="text-lg font-semibold text-(--card-foreground)">{title}</h2>
    {children}
  </section>
);

const inputClass =
  "w-full rounded-md border border-(--border) bg-(--background) px-3 py-2 text-sm text-(--foreground)";
const buttonClass =
  "inline-flex items-center justify-center gap-2 rounded-md bg-(--primary) px-4 py-2 text-sm font-medium text-(--primary-foreground) hover:bg-(--primary-hover) disabled:opacity-50";

const CopyButton: React.FC<{ text: string; label: string }> = ({ text, label }) => {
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

const ReceiveCard: React.FC<{ capSats: number; onPaid: () => void }> = ({ capSats, onPaid }) => {
  const [amount, setAmount] = React.useState("");
  const [invoice, setInvoice] = React.useState<TLedgerInvoice | null>(null);

  const create = useMutation({
    mutationFn: () => mathsWalletAPI.createLedgerInvoice(KIND, Number(amount)),
    onSuccess: (res) => setInvoice(res.data),
  });

  const { data: status } = useQuery({
    queryKey: ["hubInvoice", invoice?.id],
    queryFn: () => mathsWalletAPI.getLedgerInvoice(KIND, invoice!.id),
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
          {invoice?.status === "PAID" && (
            <p className="text-sm text-(--primary)">Received {invoice.amountSats} sats.</p>
          )}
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

const SendCard: React.FC<{ view: TLedgerView; userID: string; canSign: boolean; onDone: () => void }> = ({
  view,
  userID,
  canSign,
  onDone,
}) => {
  const [mode, setMode] = React.useState<SendMode>("send");
  const [to, setTo] = React.useState("");
  const [amount, setAmount] = React.useState("");
  const [message, setMessage] = React.useState("");

  const send = useMutation({
    mutationFn: async () => {
      const amountSats = Number(amount);
      const body =
        mode === "send"
          ? JSON.stringify({ address: to.trim(), amountSats })
          : JSON.stringify({ toAccountID: to.trim(), amountSats });
      const headers = signHubRequest(userID, mode, view.account.id, body);
      return mathsWalletAPI.sendSigned(KIND, mode, body, headers);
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
        <button type="submit" className={buttonClass} disabled={!canSign || !to || !amount || send.isPending}>
          <KeyRound className="h-4 w-4" /> {send.isPending ? "Signing and sending…" : "Sign with this browser's key and send"}
        </button>
        {!canSign && (
          <p className="text-sm text-(--muted-foreground)">Link this browser below before you can send.</p>
        )}
        {message && <p className="text-sm text-(--primary)">{message}</p>}
        {send.isError && <p className="text-sm text-(--error)">{send.error.message}</p>}
      </form>
    </Card>
  );
};

export const HubWalletPage: React.FC = () => {
  const flagEnabled = useFeatureFlagEnabled("maths-wallets");
  const userID = useAuthStore((state) => state.auth.user.id);
  const queryClient = useQueryClient();
  const [myKey, setMyKey] = React.useState<string | null>(() => (userID ? hubPublicKey(userID) : null));

  const { data, isPending, isError, error } = useQuery({
    queryKey: ["hubWallet"],
    queryFn: () => mathsWalletAPI.getLedger(KIND),
    enabled: flagEnabled === true,
  });
  const refresh = React.useCallback(() => queryClient.invalidateQueries({ queryKey: ["hubWallet"] }), [queryClient]);

  const link = useMutation({
    mutationFn: async () => {
      const key = hubPublicKey(userID) ?? createHubKey(userID);
      setMyKey(key);
      const label = navigator.userAgent.includes("Android") ? "Android browser" : "Web browser";
      return mathsWalletAPI.linkDevice(KIND, key, label);
    },
    onSuccess: refresh,
  });

  const remove = useMutation({
    mutationFn: (id: string) => mathsWalletAPI.removeDevice(KIND, id),
    onSuccess: refresh,
  });

  if (flagEnabled === undefined) return null;
  if (!flagEnabled) return <PageNotFound />;

  const view: TLedgerView | undefined = data?.data;
  const myDevice = view?.devices.find((d) => d.publicKey === myKey);
  const canSendFrom = myDevice ? new Date(myDevice.canSendAt) : null;
  const canSign = !!myDevice && !!canSendFrom && canSendFrom.getTime() <= Date.now();

  return (
    <div className="w-full max-w-3xl mx-auto px-2 sm:px-4 py-4 flex flex-col gap-4">
      <Link to="/u/maths-wallets" className="inline-flex items-center gap-1 text-sm text-(--primary) hover:underline w-fit">
        <ArrowLeft className="h-4 w-4" /> Maths Wallets
      </Link>
      <div>
        <p className="text-xs uppercase tracking-wide text-(--muted-foreground)">Level 3 · Current Standard · Lightning</p>
        <h1 className="text-2xl font-bold text-(--foreground)">Hub wallet</h1>
        <p className="text-(--muted-foreground) max-w-2xl">
          Built like BlueWallet: one Lightning node (BitcoinHighSchool.com&apos;s Blink wallet), many accounts. Every
          payment you make is approved by a secp256k1 Schnorr signature from a key that only exists on this device.{" "}
          <a
            href="https://en.wikipedia.org/wiki/Elliptic-curve_cryptography"
            target="_blank"
            rel="noreferrer"
            className="text-(--primary) hover:underline"
          >
            Learn the maths
          </a>
        </p>
      </div>

      {isPending && <Loader2 className="h-6 w-6 animate-spin text-(--muted-foreground)" />}
      {isError && <p className="text-(--error)">{error.message}</p>}

      {view && (
        <>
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
            <p className="text-xs text-(--muted-foreground) flex items-start gap-1">
              <ShieldCheck className="h-4 w-4 shrink-0" />
              Unlike Level 1–2 wallets, cracking maths won&apos;t open this one. BitcoinHighSchool.com holds these sats
              for you (up to {view.capSats.toLocaleString()} while testing).
            </p>
          </Card>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <ReceiveCard capSats={view.capSats} onPaid={refresh} />
            <SendCard view={view} userID={userID} canSign={canSign} onDone={refresh} />
          </div>

          <Card title="This device's key">
            {myDevice ? (
              <p className="text-sm text-(--card-foreground)">
                Linked. Public key <span className="font-mono">{short(myDevice.publicKey)}</span>.{" "}
                {canSign ? "It can approve payments." : `It can approve payments from ${canSendFrom?.toLocaleString()}.`}
              </p>
            ) : (
              <>
                <p className="text-sm text-(--card-foreground)">
                  This browser has no key for your wallet yet. Linking makes a new private key here; only its public key
                  is sent. {view.devices.length > 0 && "A second device must wait 24 hours before it can send."}
                </p>
                <button type="button" className={buttonClass + " self-start"} onClick={() => link.mutate()} disabled={link.isPending}>
                  <KeyRound className="h-4 w-4" /> {link.isPending ? "Linking…" : "Link this browser"}
                </button>
                {link.isError && <p className="text-sm text-(--error)">{link.error.message}</p>}
              </>
            )}
            {view.devices.length > 0 && (
              <ul className="text-sm flex flex-col gap-1">
                {view.devices.map((d) => (
                  <li key={d.id} className="flex flex-wrap items-center gap-2">
                    <span className="font-mono">{short(d.publicKey)}</span>
                    <span className="text-(--muted-foreground)">{d.label || "Device"}</span>
                    {d.publicKey === myKey && <span className="text-xs text-(--primary)">(this one)</span>}
                    <button
                      type="button"
                      className="text-xs text-(--error) hover:underline"
                      onClick={() => {
                        if (window.confirm("Remove this device? It will never be able to send again.")) remove.mutate(d.id);
                      }}
                    >
                      Remove
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </Card>

          <Card title="History">
            {view.entries.length === 0 && <p className="text-sm text-(--muted-foreground)">Nothing yet.</p>}
            <ul className="flex flex-col divide-y divide-(--border)">
              {view.entries.map((e) => (
                <li key={e.id} className="py-2 flex items-center justify-between gap-3 text-sm">
                  <div className="flex flex-col">
                    <span className="text-(--card-foreground)">
                      {ENTRY_LABEL[e.kind]} {e.status !== "SETTLED" && <span className="text-xs text-(--muted-foreground)">({e.status.toLowerCase()})</span>}
                    </span>
                    <span className="text-xs text-(--muted-foreground)">
                      {e.counterparty.startsWith("Maths Wallet ") ? "Maths Wallet " + short(e.counterparty.slice(13)) : e.counterparty} ·{" "}
                      {new Date(e.createdAt).toLocaleString()}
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
        </>
      )}
    </div>
  );
};
