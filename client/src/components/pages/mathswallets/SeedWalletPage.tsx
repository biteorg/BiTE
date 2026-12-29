import React from "react";
import { Link } from "react-router-dom";
import { useFeatureFlagEnabled } from "@posthog/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Loader2, LogOut } from "lucide-react";
import { PageNotFound } from "../common/PageNotFound";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import { useAuthStore } from "../../../stores/auth";
import { closeSeedWallet, openSeedWallet, seedPublicKey, signSeedRequest } from "../../../utils/seedKey";
import type { TLedgerView } from "../../../types/mathsWallet";
import { OpenWithWords } from "../../ui/mathswallets/OpenWithWords";
import { BountyCard } from "../../ui/mathswallets/BountyCard";
import { BalanceCard, HistoryCard, ReceiveCard, SendCard } from "../../ui/mathswallets/LedgerWalletParts";
import { headerCall, short, type TSigner } from "../../../utils/ledgerWallet";
import { SITE_BASE, useWalletBase } from "../../../utils/walletApp";
import { AndroidAppButton } from "../../ui/mathswallets/AndroidAppButton";

const KIND = "seed";

export const SeedWalletPage: React.FC = () => {
  const flagEnabled = useFeatureFlagEnabled("maths-wallets");
  const base = useWalletBase();
  const userID = useAuthStore((state) => state.auth.user.id);
  const queryClient = useQueryClient();
  const [pubKey, setPubKey] = React.useState<string | null>(() => (userID ? seedPublicKey(userID) : null));

  const sign: TSigner = React.useCallback((action, body) => signSeedRequest(userID, action, body), [userID]);
  const call = React.useMemo(() => headerCall(KIND, sign), [sign]);

  const { data, isPending, isError, error } = useQuery({
    queryKey: ["seedWallet", pubKey],
    queryFn: () => mathsWalletAPI.ledgerRequest(KIND, "GET", "", undefined, sign("view", "")),
    enabled: flagEnabled === true && !!pubKey,
  });
  const refresh = React.useCallback(() => queryClient.invalidateQueries({ queryKey: ["seedWallet"] }), [queryClient]);

  if (flagEnabled === undefined) return null;
  if (!flagEnabled) return <PageNotFound />;

  const view: TLedgerView | undefined = data?.data;

  return (
    <div className="w-full max-w-3xl mx-auto px-2 sm:px-4 py-4 flex flex-col gap-4">
      {base === SITE_BASE && (
        <Link to="/u/maths-wallets" className="inline-flex items-center gap-1 text-sm text-(--primary) hover:underline w-fit">
          <ArrowLeft className="h-4 w-4" /> Maths Wallets
        </Link>
      )}
      <div>
        <p className="text-xs uppercase tracking-wide text-(--muted-foreground)">Level 3 · Current Standard · Lightning</p>
        <h1 className="text-2xl font-bold text-(--foreground)">Seed wallet</h1>
        <p className="text-(--muted-foreground) max-w-2xl">
          Built like Phoenix: 12 words (BIP-39) grow a 512-bit seed, and the seed grows this wallet&apos;s key (BIP-32).
          The words never leave this device; BitcoinHighSchool.com sees only the public key and signatures.{" "}
          <Link to={`${base}/wiki/seed-words-bip39`} className="text-(--primary) hover:underline">
            Learn the maths
          </Link>{" "}
          ·{" "}
          <Link to={`${base}/wiki/wallet-info-seed`} className="text-(--primary) hover:underline">
            About this wallet
          </Link>
        </p>
        <div className="mt-2">
          <AndroidAppButton app="seed" title="Seed wallet" />
        </div>
      </div>

      {!pubKey && (
        <OpenWithWords
          onOpen={(words) => {
            setPubKey(openSeedWallet(userID, words));
          }}
        />
      )}

      {pubKey && isPending && <Loader2 className="h-6 w-6 animate-spin text-(--muted-foreground)" />}
      {pubKey && isError && <p className="text-(--error)">{error.message}</p>}

      {pubKey && view && (
        <>
          <BalanceCard
            view={view}
            note={
              <>
                Opened by your 12 words (key <span className="font-mono">{short(pubKey)}</span>). Anyone signed in with
                the same words opens this same wallet. BitcoinHighSchool.com holds the sats (up to{" "}
                {view.capSats.toLocaleString()} while testing).
              </>
            }
          />
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <ReceiveCard kind={KIND} capSats={view.capSats} call={call} onPaid={refresh} />
            <SendCard
              call={call}
              canSign
              cantSignNote=""
              buttonLabel="Sign with your words' key and send"
              onDone={refresh}
            />
          </div>
          <HistoryCard entries={view.entries} />
          <BountyCard kind="SEED" />
          <button
            type="button"
            className="inline-flex items-center gap-2 self-start text-sm text-(--muted-foreground) hover:underline"
            onClick={() => {
              if (window.confirm("Close the wallet on this device? You'll need your 12 words to open it again.")) {
                closeSeedWallet(userID);
                setPubKey(null);
              }
            }}
          >
            <LogOut className="h-4 w-4" /> Close wallet on this device
          </button>
        </>
      )}
    </div>
  );
};
