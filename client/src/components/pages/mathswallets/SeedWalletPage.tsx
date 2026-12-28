import React from "react";
import { Link } from "react-router-dom";
import { useFeatureFlagEnabled } from "@posthog/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { AlertTriangle, ArrowLeft, Loader2, LogOut, Sprout } from "lucide-react";
import { PageNotFound } from "../common/PageNotFound";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import { useAuthStore } from "../../../stores/auth";
import {
  closeSeedWallet,
  newSeedWords,
  normaliseWords,
  openSeedWallet,
  seedPublicKey,
  signSeedRequest,
  wordsAreValid,
} from "../../../utils/seedKey";
import type { TLedgerView } from "../../../types/mathsWallet";
import {
  BalanceCard,
  Card,
  HistoryCard,
  ReceiveCard,
  SendCard,
} from "../../ui/mathswallets/LedgerWalletParts";
import { buttonClass, inputClass, short, type TSigner } from "../../../utils/ledgerWallet";

const KIND = "seed";

const OpenWallet: React.FC<{ onOpen: (words: string) => void }> = ({ onOpen }) => {
  const [mode, setMode] = React.useState<"choose" | "new" | "restore">("choose");
  const [words, setWords] = React.useState("");
  const [wroteThemDown, setWroteThemDown] = React.useState(false);
  const [typed, setTyped] = React.useState("");
  const typedValid = wordsAreValid(typed);

  return (
    <Card title="Open a Seed wallet">
      <p className="text-sm text-(--card-foreground) flex items-start gap-2">
        <AlertTriangle className="h-4 w-4 shrink-0 text-(--error) mt-0.5" />
        Never type the words of a real Bitcoin wallet here. These words are for Maths Wallets only.
      </p>

      {mode === "choose" && (
        <div className="flex flex-wrap gap-2">
          <button
            type="button"
            className={buttonClass}
            onClick={() => {
              setWords(newSeedWords());
              setMode("new");
            }}
          >
            <Sprout className="h-4 w-4" /> Make new words
          </button>
          <button type="button" className={buttonClass} onClick={() => setMode("restore")}>
            I have my 12 words
          </button>
        </div>
      )}

      {mode === "new" && (
        <>
          <p className="text-sm text-(--card-foreground)">
            Write these 12 words down, in order, on paper. They are the wallet: anyone with them can open it and spend
            its sats, on any device.
          </p>
          <ol className="grid grid-cols-3 gap-2 text-sm font-mono">
            {words.split(" ").map((w, i) => (
              <li key={i} className="rounded border border-(--border) px-2 py-1">
                <span className="text-(--muted-foreground)">{i + 1}.</span> {w}
              </li>
            ))}
          </ol>
          <label className="flex items-center gap-2 text-sm">
            <input type="checkbox" checked={wroteThemDown} onChange={(e) => setWroteThemDown(e.target.checked)} />I wrote
            them down
          </label>
          <button type="button" className={buttonClass + " self-start"} disabled={!wroteThemDown} onClick={() => onOpen(words)}>
            Open my wallet
          </button>
        </>
      )}

      {mode === "restore" && (
        <form
          className="flex flex-col gap-2"
          onSubmit={(e) => {
            e.preventDefault();
            if (typedValid) onOpen(typed);
          }}
        >
          <textarea
            className={inputClass}
            rows={3}
            value={typed}
            onChange={(e) => setTyped(e.target.value)}
            placeholder="word1 word2 … word12"
            autoCapitalize="none"
            autoComplete="off"
            spellCheck={false}
          />
          {typed && !typedValid && (
            <p className="text-sm text-(--muted-foreground)">
              {normaliseWords(typed).split(" ").length} of 12 words. Check the spelling and order: the last word is a
              checksum, so a mistake shows up here.
            </p>
          )}
          <button type="submit" className={buttonClass + " self-start"} disabled={!typedValid}>
            Open wallet
          </button>
        </form>
      )}
    </Card>
  );
};

export const SeedWalletPage: React.FC = () => {
  const flagEnabled = useFeatureFlagEnabled("maths-wallets");
  const userID = useAuthStore((state) => state.auth.user.id);
  const queryClient = useQueryClient();
  const [pubKey, setPubKey] = React.useState<string | null>(() => (userID ? seedPublicKey(userID) : null));

  const sign: TSigner = React.useCallback((action, body) => signSeedRequest(userID, action, body), [userID]);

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
      <Link to="/u/maths-wallets" className="inline-flex items-center gap-1 text-sm text-(--primary) hover:underline w-fit">
        <ArrowLeft className="h-4 w-4" /> Maths Wallets
      </Link>
      <div>
        <p className="text-xs uppercase tracking-wide text-(--muted-foreground)">Level 3 · Current Standard · Lightning</p>
        <h1 className="text-2xl font-bold text-(--foreground)">Seed wallet</h1>
        <p className="text-(--muted-foreground) max-w-2xl">
          Built like Phoenix: 12 words (BIP-39) grow a 512-bit seed, and the seed grows this wallet&apos;s key (BIP-32).
          The words never leave this device; BitcoinHighSchool.com sees only the public key and signatures.{" "}
          <Link to="/u/maths-wallets/wiki/seed-words-bip39" className="text-(--primary) hover:underline">
            Learn the maths
          </Link>{" "}
          ·{" "}
          <Link to="/u/maths-wallets/wiki/wallet-info-seed" className="text-(--primary) hover:underline">
            About this wallet
          </Link>
        </p>
      </div>

      {!pubKey && (
        <OpenWallet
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
            <ReceiveCard kind={KIND} capSats={view.capSats} sign={sign} onPaid={refresh} />
            <SendCard
              kind={KIND}
              sign={sign}
              canSign
              cantSignNote=""
              buttonLabel="Sign with your words' key and send"
              onDone={refresh}
            />
          </div>
          <HistoryCard entries={view.entries} />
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
