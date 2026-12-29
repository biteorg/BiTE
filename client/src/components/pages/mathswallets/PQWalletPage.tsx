import React from "react";
import { Link } from "react-router-dom";
import { useFeatureFlagEnabled } from "@posthog/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Loader2, LogOut } from "lucide-react";
import { PageNotFound } from "../common/PageNotFound";
import { useAuthStore } from "../../../stores/auth";
import { closePQWallet, openPQWallet, pqCall, pqKeyID, type TPQKind } from "../../../utils/pqKey";
import { short } from "../../../utils/ledgerWallet";
import type { TLedgerView } from "../../../types/mathsWallet";
import { OpenWithWords } from "../../ui/mathswallets/OpenWithWords";
import { BountyCard } from "../../ui/mathswallets/BountyCard";
import { BalanceCard, Card, HistoryCard, ReceiveCard, SendCard } from "../../ui/mathswallets/LedgerWalletParts";
import { SITE_BASE, useWalletBase } from "../../../utils/walletApp";
import { AndroidAppButton } from "../../ui/mathswallets/AndroidAppButton";

const INFO: Record<
  TPQKind,
  { title: string; algorithm: string; pk: string; sig: string; learn: string; about: string; blurb: string }
> = {
  lattice: {
    title: "Lattice wallet",
    algorithm: "ML-DSA-44 (NIST FIPS 204)",
    pk: "1,312 bytes",
    sig: "2,420 bytes",
    learn: "lattice-cryptography",
    about: "wallet-info-lattice",
    blurb:
      "A hypothetical post-quantum wallet. Your 12 words grow a lattice key: its security rests on finding short vectors in huge lattices, a problem no known quantum algorithm solves quickly.",
  },
  hash: {
    title: "Hash wallet",
    algorithm: "SLH-DSA-SHA2-128s (NIST FIPS 205)",
    pk: "32 bytes",
    sig: "7,856 bytes",
    learn: "hash-based-signatures",
    about: "wallet-info-hash",
    blurb:
      "A hypothetical post-quantum wallet locked only by hash functions: its one assumption is that SHA-256 stays one-way. Signing takes a moment, because each signature is a path through a tree of hashes.",
  },
};

export const PQWalletPage: React.FC<{ kind: TPQKind }> = ({ kind }) => {
  const flagEnabled = useFeatureFlagEnabled("maths-wallets");
  const base = useWalletBase();
  const userID = useAuthStore((state) => state.auth.user.id);
  const queryClient = useQueryClient();
  const info = INFO[kind];
  const [keyID, setKeyID] = React.useState<string | null>(() => (userID ? pqKeyID(kind, userID) : null));
  const call = React.useMemo(() => pqCall(kind, userID), [kind, userID]);

  const { data, isPending, isError, error } = useQuery({
    queryKey: ["pqWallet", kind, keyID],
    queryFn: () => call("view", "POST", "", ""),
    enabled: flagEnabled === true && !!keyID,
  });
  const refresh = React.useCallback(() => queryClient.invalidateQueries({ queryKey: ["pqWallet", kind] }), [queryClient, kind]);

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
        <p className="text-xs uppercase tracking-wide text-(--muted-foreground)">Level 4 · Future Standard? · Lightning</p>
        <h1 className="text-2xl font-bold text-(--foreground)">{info.title}</h1>
        <p className="text-(--muted-foreground) max-w-2xl">
          {info.blurb}{" "}
          <Link to={`${base}/wiki/${info.learn}`} className="text-(--primary) hover:underline">
            Learn the maths
          </Link>{" "}
          ·{" "}
          <Link to={`${base}/wiki/${info.about}`} className="text-(--primary) hover:underline">
            About this wallet
          </Link>
        </p>
        <div className="mt-2">
          <AndroidAppButton app={kind} title={info.title} />
        </div>
      </div>

      <Card title="Today's keys vs this wallet's">
        <table className="text-sm w-full">
          <thead>
            <tr className="text-left text-(--muted-foreground)">
              <th className="py-1 font-medium">Signature</th>
              <th className="py-1 font-medium">Public key</th>
              <th className="py-1 font-medium">Signature size</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td className="py-1">Schnorr on secp256k1 (Hub, Seed)</td>
              <td className="py-1">32 bytes</td>
              <td className="py-1">64 bytes</td>
            </tr>
            <tr>
              <td className="py-1 font-medium">{info.algorithm}</td>
              <td className="py-1">{info.pk}</td>
              <td className="py-1">{info.sig}</td>
            </tr>
          </tbody>
        </table>
        <p className="text-xs text-(--muted-foreground)">
          Hypothetical: post-quantum maths protects your BitcoinHighSchool.com wallet account. Lightning and Blink
          underneath still use today&apos;s elliptic curves.
        </p>
      </Card>

      {!keyID && (
        <OpenWithWords
          title={`Open a ${info.title}`}
          onOpen={(words) => {
            setKeyID(openPQWallet(kind, userID, words));
          }}
        />
      )}

      {keyID && isPending && <Loader2 className="h-6 w-6 animate-spin text-(--muted-foreground)" />}
      {keyID && isError && <p className="text-(--error)">{error.message}</p>}

      {keyID && view && (
        <>
          <BalanceCard
            view={view}
            note={
              <>
                Opened by your 12 words (key ID <span className="font-mono">{short(keyID)}</span>). Anyone signed in with
                the same words opens this same wallet. BitcoinHighSchool.com holds the sats (up to{" "}
                {view.capSats.toLocaleString()} while testing).
              </>
            }
          />
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <ReceiveCard kind={kind} capSats={view.capSats} call={call} onPaid={refresh} pollMs={kind === "hash" ? 6000 : 3000} />
            <SendCard
              call={call}
              canSign
              cantSignNote=""
              buttonLabel={`Sign with ${kind === "lattice" ? "ML-DSA" : "SLH-DSA"} and send`}
              onDone={refresh}
            />
          </div>
          <HistoryCard entries={view.entries} />
          <BountyCard kind={kind === "lattice" ? "LATTICE" : "HASH"} />
          <button
            type="button"
            className="inline-flex items-center gap-2 self-start text-sm text-(--muted-foreground) hover:underline"
            onClick={() => {
              if (window.confirm("Close the wallet on this device? You'll need your 12 words to open it again.")) {
                closePQWallet(kind, userID);
                setKeyID(null);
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

export const LatticeWalletPage: React.FC = () => <PQWalletPage kind="lattice" />;
export const HashWalletPage: React.FC = () => <PQWalletPage kind="hash" />;
