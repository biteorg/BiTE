import React, { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useFeatureFlagEnabled, usePostHog } from "@posthog/react";
import { AlertTriangle, ArrowLeft, BookOpen, Loader2, PartyPopper } from "lucide-react";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import {
  MATHS_LEVEL_NAMES,
  type TMathsWallet,
  type TPuzzleWalletView,
  type TMathsWalletPage,
  type TMathsWalletScheme,
  isNumericScheme,
  SCHEME_NAMES,
  SCHEME_WIKI_SLUG,
  defaultInfoSlug,
  brainwalletHashes,
  normalisePhrase,
} from "../../../types/mathsWallet";
import { Button } from "../../ui/shared/Btn";
import { MathsMarkdown } from "../../ui/mathswallets/MathsMarkdown";
import { NetworkChip, WalletStatusChip } from "../../ui/mathswallets/MathsWalletList";
import { PageNotFound } from "../common/PageNotFound";
import { BalanceCard, HistoryCard, ReceiveCard, SendCard } from "../../ui/mathswallets/LedgerWalletParts";
import { headerCall } from "../../../utils/ledgerWallet";
import { SITE_BASE, useWalletBase } from "../../../utils/walletApp";
import { AndroidAppButton } from "../../ui/mathswallets/AndroidAppButton";

const COMMON_FACTS = `
- This wallet is **deliberately weak**. That is the lesson.
- It is **your own copy**, with its own puzzle. The puzzle's answer is the wallet's **key**: you need it to crack the wallet and again for every send.
- It can hold up to **500 sats**. The first 10 players to crack their copy get **100 sats** in it.
- Anyone who signs in to your account could crack this maths and take what's inside. Move sats you want to keep to your own Blink wallet.
`;

const DEFAULT_FACTS: Record<TMathsWalletScheme, string> = {
  CAESAR: `## Before you play

- This wallet is guarded by a **Caesar cipher**: every letter is shifted along the alphabet by the same secret number $k$.
- Encrypting: $E(x) = (x + k) \\bmod 26$, where A = 0, B = 1, …, Z = 25.
- Decrypting: $D(y) = (y - k) \\bmod 26$.
- There are only 25 useful keys. A patient human can try them all on paper.
${COMMON_FACTS}`,
  PYTHAGORAS: `## Before you play

- This wallet's key is the **missing side of a right triangle**.
- Pythagoras' theorem: for legs $a$, $b$ and hypotenuse $c$, $a^2 + b^2 = c^2$.
- Missing hypotenuse: $c = \\sqrt{a^2 + b^2}$. Missing leg: $a = \\sqrt{c^2 - b^2}$.
- Whole-number answers come from **Pythagorean triples** like 3-4-5 and 5-12-13.
${COMMON_FACTS}`,
  POLYNOMIAL: `## Before you play

- This wallet's key is the **next term** of a sequence made by a hidden polynomial $f(x)$ of degree up to 4.
- You see $f(1)$ to $f(5)$; the key is $f(6)$.
- **Method of finite differences**: subtract each term from the next, then repeat on the new row. For a degree-$n$ polynomial, the $n$-th row is constant.
- Extend the constant row, then add back up the rows to get $f(6)$.
${COMMON_FACTS}`,
  BRAINWALLET: `## Before you play

- A **brainwallet** turns a phrase you remember into a Bitcoin private key: $k = \\text{SHA-256}(\\text{phrase})$.
- Popular around 2011–2015. Attackers hashed millions of common phrases and emptied every wallet whose phrase was guessable.
- **SHA-256** is a one-way hash: easy to compute, practically impossible to reverse. The weakness is the *phrase*, not the maths.
- You see the key's fingerprint, $\\text{SHA-256}(k)$. Guess phrases, hash them twice, and compare.
- Use the **Try a phrase** tool below. It runs in your browser and doesn't use up your tries.
${COMMON_FACTS}`,
  RSA: `## Before you play

- **RSA** (1977): public key $(n, e)$ with $n = p \\times q$ for two secret primes; message $m$ is encrypted as $c = m^e \\bmod n$.
- To decrypt you need $d = e^{-1} \\bmod \\varphi(n)$, where $\\varphi(n) = (p-1)(q-1)$. That needs $p$ and $q$.
- Real RSA uses 2048-bit $n$. In 1999, a 512-bit $n$ (RSA-155) was factored, retiring 512-bit keys.
- This wallet's $n$ is at most $10^{12}$: small enough to factor by trial division up to $\\sqrt{n}$.
- Factor $n$, compute $\\varphi(n)$ and $d$, then $m = c^d \\bmod n$. The key is $m$.
${COMMON_FACTS}`,
};

const usePage = (slug: string, enabled: boolean) =>
  useQuery({
    queryKey: ["mathswallet-page", slug],
    queryFn: () => mathsWalletAPI.getPage({ slug }),
    enabled: enabled && !!slug,
    retry: false,
  });

/** Hashes guesses in the browser so players can test phrases without spending tries. */
const PhraseTester: React.FC<{ clue: string }> = ({ clue }) => {
  const [guess, setGuess] = useState("");
  const [result, setResult] = useState<{ privateKey: string; fingerprint: string } | null>(null);
  const target = (clue.match(/[0-9a-f]{64}/) ?? [""])[0];

  useEffect(() => {
    let cancelled = false;
    if (!normalisePhrase(guess)) {
      setResult(null);
      return;
    }
    brainwalletHashes(guess).then((h) => !cancelled && setResult(h));
    return () => {
      cancelled = true;
    };
  }, [guess]);

  const match = !!result && result.fingerprint === target;
  return (
    <div className="rounded-md border border-(--border) bg-(--background) p-3 flex flex-col gap-2 text-sm">
      <p className="font-medium">Try a phrase (in your browser, free)</p>
      <input
        className="rounded-md border border-(--border) bg-(--background) px-3 py-2 font-mono focus:outline-none focus:ring-2 focus:ring-(--ring)"
        placeholder="type a guess"
        value={guess}
        autoComplete="off"
        onChange={(e) => setGuess(e.target.value)}
      />
      {result && (
        <div className="font-mono text-xs break-all flex flex-col gap-1">
          <span>
            <span className="text-(--muted-foreground)">phrase used: </span>"{normalisePhrase(guess)}"
          </span>
          <span>
            <span className="text-(--muted-foreground)">key = SHA-256(phrase): </span>
            {result.privateKey}
          </span>
          <span>
            <span className="text-(--muted-foreground)">fingerprint = SHA-256(key): </span>
            {result.fingerprint}
          </span>
          <span className={match ? "text-(--primary) font-semibold" : "text-(--muted-foreground)"}>
            {match ? "✓ Matches the wallet! Type this phrase in the box above." : "✗ Doesn't match the wallet's fingerprint."}
          </span>
        </div>
      )}
    </div>
  );
};

export const MathsWalletPlayPage: React.FC = () => {
  const flagEnabled = useFeatureFlagEnabled("maths-wallets");
  const base = useWalletBase();
  const posthog = usePostHog();
  const queryClient = useQueryClient();
  const { slug = "" } = useParams();
  const [answer, setAnswer] = useState("");
  const [agreeTick, setAgreeTick] = useState(false);
  const [feedback, setFeedback] = useState<{ kind: "wrong" | "error"; text: string } | null>(null);

  const walletQuery = useQuery({
    queryKey: ["mathswallet-wallet", slug],
    queryFn: () => mathsWalletAPI.getWallet({ slug }),
    enabled: !!flagEnabled && !!slug,
  });
  const wallet: TMathsWallet | undefined = walletQuery.data?.data;

  // The user's own copy: their puzzle, balance and history.
  const mineQuery = useQuery({
    queryKey: ["mathswallet-mine", slug],
    queryFn: () => mathsWalletAPI.getMyPuzzleWallet(slug),
    enabled: !!wallet?.agreed && wallet.status !== "PAUSED",
  });
  const mine: TPuzzleWalletView | undefined = mineQuery.data?.data;
  const [giftMessage, setGiftMessage] = useState("");

  const factsQuery = usePage(wallet?.factsSlug ?? "", !!wallet && !wallet.agreed);
  const infoQuery = usePage(
    wallet ? wallet.infoSlug || defaultInfoSlug(wallet.scheme) : "",
    !!wallet,
  );

  useEffect(() => {
    if (wallet) posthog?.capture("maths_wallet_opened", { wallet: wallet.slug, level: wallet.level });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [wallet?.slug]);

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["mathswallet-wallet", slug] });
    queryClient.invalidateQueries({ queryKey: ["mathswallet-wallets"] });
    queryClient.invalidateQueries({ queryKey: ["mathswallet-mine", slug] });
  };

  const agree = useMutation({
    mutationFn: mathsWalletAPI.agreeWallet,
    onSuccess: () => {
      posthog?.capture("maths_wallet_facts_accepted", { wallet: slug });
      refresh();
    },
    onError: (e: Error) => setFeedback({ kind: "error", text: e.message }),
  });

  const crack = useMutation({
    mutationFn: mathsWalletAPI.crackMyPuzzleWallet,
    onSuccess: (res: { data: { correct: boolean; giftSats: number; attemptsLeft?: number } }) => {
      posthog?.capture("maths_wallet_crack_attempt", { wallet: slug, correct: res.data.correct });
      if (res.data.correct) {
        setFeedback(null);
        setAnswer("");
        setGiftMessage(
          res.data.giftSats > 0
            ? `You cracked it! ${res.data.giftSats} sats have been put in your wallet.`
            : "You cracked it! The answer is now your wallet's key.",
        );
      } else {
        setFeedback({
          kind: "wrong",
          text: `Not quite. ${res.data.attemptsLeft ?? 0} tries left this hour, so check your working on paper.`,
        });
      }
      refresh();
    },
    onError: (e: Error) => {
      setFeedback({ kind: "error", text: e.message });
      refresh();
    },
  });

  if (flagEnabled === undefined) return null;
  if (!flagEnabled) return <PageNotFound />;

  const facts: TMathsWalletPage | undefined = factsQuery.data?.data;
  const info: TMathsWalletPage | undefined = infoQuery.data?.data;

  return (
    <div className="w-full max-w-3xl mx-auto px-2 sm:px-4 py-4 flex flex-col gap-6">
      {base === SITE_BASE && (
        <Link
          to="/u/maths-wallets"
          className="inline-flex items-center gap-1 text-sm text-(--muted-foreground) hover:text-(--foreground)"
        >
          <ArrowLeft className="h-4 w-4" /> Maths Wallets
        </Link>
      )}

      {walletQuery.isPending && <p className="text-(--muted-foreground)">Loading wallet…</p>}
      {walletQuery.isError && (
        <p className="text-(--muted-foreground)">{(walletQuery.error as Error).message}</p>
      )}

      {wallet && (
        <>
          <header className="flex flex-col gap-2">
            <p className="text-xs uppercase tracking-wide text-(--muted-foreground)">
              Level {wallet.level} · {MATHS_LEVEL_NAMES[wallet.level]} · {SCHEME_NAMES[wallet.scheme] ?? wallet.scheme}
            </p>
            <h1 className="text-2xl font-bold text-(--foreground)">{wallet.title}</h1>
            <div className="flex flex-wrap items-center gap-2">
              <WalletStatusChip wallet={wallet} />
              <NetworkChip network={wallet.network} />
            </div>
            {SCHEME_WIKI_SLUG[wallet.scheme] && (
              <Link
                to={`${base}/wiki/${SCHEME_WIKI_SLUG[wallet.scheme]}`}
                className="inline-flex items-center gap-1 text-sm text-(--primary) hover:underline w-fit"
              >
                <BookOpen className="h-4 w-4" /> Learn the maths
              </Link>
            )}
            <AndroidAppButton app={wallet.scheme.toLowerCase()} title={wallet.title} />
          </header>

          {!wallet.agreed && wallet.status !== "PAUSED" && (
            <section className="rounded-(--radius) border border-(--border) bg-(--card) p-4 flex flex-col gap-4">
              <h2 className="text-lg font-semibold">Maths facts (our Terms &amp; Conditions)</h2>
              <div className="max-h-[50vh] overflow-y-auto pr-2">
                <MathsMarkdown markdown={facts?.bodyMarkdown || DEFAULT_FACTS[wallet.scheme] || DEFAULT_FACTS.CAESAR} pageSlug={facts?.slug} />
              </div>
              <label className="flex items-start gap-2 text-sm">
                <input
                  type="checkbox"
                  className="mt-1 accent-(--primary)"
                  checked={agreeTick}
                  onChange={(e) => setAgreeTick(e.target.checked)}
                />
                I have read the maths facts and understand this wallet is deliberately weak.
              </label>
              <Button
                type="button"
                className="w-full sm:w-48"
                disabled={!agreeTick || agree.isPending}
                onClick={() => agree.mutate({ slug: wallet.slug })}
              >
                {agree.isPending ? <Loader2 className="h-4 w-4 animate-spin" /> : "I agree, open wallet"}
              </Button>
            </section>
          )}

          {wallet.agreed && mineQuery.isPending && wallet.status !== "PAUSED" && (
            <p className="text-(--muted-foreground)">Opening your wallet…</p>
          )}
          {wallet.agreed && mineQuery.isError && (
            <p className="text-(--muted-foreground)">{(mineQuery.error as Error).message}</p>
          )}

          {mine && (
            <>
              <p className="rounded-md border border-(--border) bg-(--card) p-3 text-sm flex items-start gap-2">
                <AlertTriangle className="h-4 w-4 shrink-0 text-(--error) mt-0.5" />
                This is your own copy. Its key is the puzzle's answer, so anyone who signs in to your account could
                crack it and take what&apos;s inside. Keep only small amounts here (up to {mine.capSats} sats).
              </p>

              <section className="rounded-(--radius) border border-(--border) bg-(--card) p-4 flex flex-col gap-4">
                <div>
                  <p className="text-sm text-(--muted-foreground) mb-1">
                    {wallet.scheme === "CAESAR" ? "Your wallet's secret, encrypted:" : "Your wallet's puzzle:"}
                  </p>
                  <p
                    className={`font-mono text-(--foreground) ${
                      wallet.scheme === "CAESAR" ? "text-2xl sm:text-3xl tracking-widest break-all" : "text-lg sm:text-xl break-all"
                    }`}
                  >
                    {mine.puzzle.clue}
                  </p>
                </div>
                {mine.puzzle.hint && (
                  <div className="text-sm">
                    <MathsMarkdown markdown={`**Hint:** ${mine.puzzle.hint}`} pageSlug={wallet.slug} />
                  </div>
                )}

                {mine.cracked ? (
                  <p className="flex items-center gap-2 text-(--primary) font-medium">
                    <PartyPopper className="h-5 w-5" /> Cracked. You know this wallet&apos;s key: type it to send.
                  </p>
                ) : (
                  <>
                    <p className="text-sm text-(--muted-foreground)">
                      {mine.giftsLeft > 0
                        ? `First-crack gift: ${mine.giftSats} sats for the first 10 players (${mine.giftsLeft} left).`
                        : "All 10 first-crack gifts have been given. You can still crack it and use it as a wallet."}
                    </p>
                    <form
                      className="flex flex-col sm:flex-row gap-2"
                      onSubmit={(e) => {
                        e.preventDefault();
                        setFeedback(null);
                        crack.mutate({ slug: wallet.slug, answer });
                      }}
                    >
                      <input
                        className={`flex-1 rounded-md border border-(--border) bg-(--background) px-3 py-2 font-mono
                         focus:outline-none focus:ring-2 focus:ring-(--ring) ${wallet.scheme === "CAESAR" ? "uppercase" : ""}`}
                        placeholder={
                          isNumericScheme(wallet.scheme)
                            ? "Type a whole number"
                            : wallet.scheme === "BRAINWALLET"
                              ? "Type the phrase"
                              : "Type the decrypted words"
                        }
                        inputMode={wallet.scheme === "PYTHAGORAS" || wallet.scheme === "RSA" ? "numeric" : "text"}
                        value={answer}
                        maxLength={200}
                        autoComplete="off"
                        onChange={(e) => setAnswer(e.target.value)}
                      />
                      <Button type="submit" className="sm:w-40" disabled={!answer.trim() || crack.isPending}>
                        {crack.isPending ? <Loader2 className="h-4 w-4 animate-spin" /> : "Crack it"}
                      </Button>
                    </form>
                  </>
                )}
                {giftMessage && <p className="text-sm text-(--primary) font-medium">{giftMessage}</p>}
                {wallet.scheme === "BRAINWALLET" && <PhraseTester clue={mine.puzzle.clue} />}
              </section>

              <BalanceCard
                view={mine}
                note={<>Holds up to {mine.capSats} sats. Send them on to your own Blink wallet to keep them safe.</>}
              />
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <ReceiveCard
                  kind={mine.ledgerKind}
                  capSats={mine.capSats}
                  call={headerCall(mine.ledgerKind, () => undefined)}
                  onPaid={refresh}
                />
                <SendCard
                  call={headerCall(mine.ledgerKind, () => undefined)}
                  canSign
                  cantSignNote=""
                  buttonLabel="Unlock with the key and send"
                  keyLabel="This wallet's key (the puzzle's answer)"
                  onDone={refresh}
                />
              </div>
              <HistoryCard entries={mine.entries} />
            </>
          )}

          {wallet.status === "PAUSED" && (
            <p className="rounded-(--radius) border border-(--border) bg-(--card) p-4 text-(--muted-foreground)">
              This wallet is closed for now. Come back soon.
            </p>
          )}

          {feedback && (
            <p
              className={`rounded-md px-3 py-2 text-sm ${
                feedback.kind === "wrong" ? "bg-(--muted) text-(--foreground)" : "bg-(--error)/10 text-(--error)"
              }`}
            >
              {feedback.text}
            </p>
          )}

          {info && (
            <section className="border-t border-(--border) pt-4">
              <h2 className="text-lg font-semibold mb-2">About this wallet</h2>
              <MathsMarkdown markdown={info.bodyMarkdown ?? ""} pageSlug={info.slug} />
            </section>
          )}
        </>
      )}
    </div>
  );
};
