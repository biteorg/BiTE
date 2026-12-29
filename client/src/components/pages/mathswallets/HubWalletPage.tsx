import React from "react";
import { Link } from "react-router-dom";
import { useFeatureFlagEnabled } from "@posthog/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, KeyRound, Loader2, ShieldCheck } from "lucide-react";
import { PageNotFound } from "../common/PageNotFound";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import { useAuthStore } from "../../../stores/auth";
import { createHubKey, hubPublicKey, signHubRequest } from "../../../utils/hubKey";
import type { TLedgerView } from "../../../types/mathsWallet";
import { BountyCard } from "../../ui/mathswallets/BountyCard";
import {
  BalanceCard,
  Card,
  HistoryCard,
  ReceiveCard,
  SendCard,
} from "../../ui/mathswallets/LedgerWalletParts";
import { buttonClass, headerCall, short, type TSigner } from "../../../utils/ledgerWallet";
import { SITE_BASE, useWalletBase } from "../../../utils/walletApp";
import { AndroidAppButton } from "../../ui/mathswallets/AndroidAppButton";

const KIND = "hub";

export const HubWalletPage: React.FC = () => {
  const flagEnabled = useFeatureFlagEnabled("maths-wallets");
  const base = useWalletBase();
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

  const view: TLedgerView | undefined = data?.data;

  // Hub wallets sign only sends and transfers; receiving needs no key.
  const sign: TSigner = React.useCallback(
    (action, body) =>
      (action === "send" || action === "transfer") && view
        ? signHubRequest(userID, action, view.account.id, body)
        : undefined,
    [userID, view],
  );
  const call = React.useMemo(() => headerCall(KIND, sign), [sign]);

  if (flagEnabled === undefined) return null;
  if (!flagEnabled) return <PageNotFound />;

  const myDevice = view?.devices.find((d) => d.publicKey === myKey);
  const canSendFrom = myDevice ? new Date(myDevice.canSendAt) : null;
  const canSign = !!myDevice && !!canSendFrom && canSendFrom.getTime() <= Date.now();

  return (
    <div className="w-full max-w-3xl mx-auto px-2 sm:px-4 py-4 flex flex-col gap-4">
      {base === SITE_BASE && (
        <Link to="/u/maths-wallets" className="inline-flex items-center gap-1 text-sm text-(--primary) hover:underline w-fit">
          <ArrowLeft className="h-4 w-4" /> Maths Wallets
        </Link>
      )}
      <div>
        <p className="text-xs uppercase tracking-wide text-(--muted-foreground)">Level 3 · Current Standard · Lightning</p>
        <h1 className="text-2xl font-bold text-(--foreground)">Hub wallet</h1>
        <p className="text-(--muted-foreground) max-w-2xl">
          Built like BlueWallet: one Lightning node (BitcoinHighSchool.com&apos;s Blink wallet), many accounts. Every
          payment you make is approved by a secp256k1 Schnorr signature from a key that only exists on this device.{" "}
          <Link to={`${base}/wiki/schnorr-signatures`} className="text-(--primary) hover:underline">
            Learn the maths
          </Link>{" "}
          ·{" "}
          <Link to={`${base}/wiki/wallet-info-hub`} className="text-(--primary) hover:underline">
            About this wallet
          </Link>
        </p>
        <div className="mt-2">
          <AndroidAppButton app="hub" title="Hub wallet" />
        </div>
      </div>

      {isPending && <Loader2 className="h-6 w-6 animate-spin text-(--muted-foreground)" />}
      {isError && <p className="text-(--error)">{error.message}</p>}

      {view && (
        <>
          <BalanceCard
            view={view}
            note={
              <span className="flex items-start gap-1">
                <ShieldCheck className="h-4 w-4 shrink-0" />
                Unlike Level 1–2 wallets, cracking maths won&apos;t open this one. BitcoinHighSchool.com holds these sats
                for you (up to {view.capSats.toLocaleString()} while testing).
              </span>
            }
          />

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <ReceiveCard kind={KIND} capSats={view.capSats} call={call} onPaid={refresh} />
            <SendCard
              call={call}
              canSign={canSign}
              cantSignNote="Link this browser below before you can send."
              buttonLabel="Sign with this browser's key and send"
              onDone={refresh}
            />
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

          <HistoryCard entries={view.entries} />
          <BountyCard kind="HUB" />
        </>
      )}
    </div>
  );
};
