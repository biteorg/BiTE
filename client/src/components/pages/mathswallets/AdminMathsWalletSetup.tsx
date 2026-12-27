import React, { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useFeatureFlagEnabled } from "@posthog/react";
import { ArrowLeft, Eye, EyeOff, Loader2 } from "lucide-react";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import { useNotificationStore } from "../../../stores/notification";
import {
  caesarEncrypt,
  evalPolynomial,
  polynomialClue,
  pythagorasClue,
  SCHEME_NAMES,
  SCHEME_LEVEL,
  brainwalletClue,
  brainwalletHashes,
  normalisePhrase,
  rsaPuzzle,
  type TMathsWalletScheme,
  type TMathsWallet,
  type TMathsWalletPage,
} from "../../../types/mathsWallet";
import { Button } from "../../ui/shared/Btn";
import { PageNotFound } from "../common/PageNotFound";

const SLUG_RE = /^[a-z0-9]+(-[a-z0-9]+)*$/;
const inputCls =
  "w-full rounded-md border border-(--border) bg-(--background) px-3 py-2 text-sm " +
  "focus:outline-none focus:ring-2 focus:ring-(--ring)";

export const AdminMathsWalletSetup: React.FC = () => {
  const flagEnabled = useFeatureFlagEnabled("maths-wallets");
  const params = useParams();
  const isNew = !params.slug;
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const showCardNotification = useNotificationStore((s) => s.showCardNotification);
  const hideCardNotification = useNotificationStore((s) => s.hideCardNotification);

  const [slug, setSlug] = useState(params.slug ?? "");
  const [title, setTitle] = useState("");
  const [network, setNetwork] = useState<"LIGHTNING" | "MAINCHAIN">("LIGHTNING");
  const [scheme, setScheme] = useState<TMathsWalletScheme>("CAESAR");
  const [sideA, setSideA] = useState(20);
  const [sideB, setSideB] = useState(21);
  const [sideC, setSideC] = useState(29);
  const [hiddenSide, setHiddenSide] = useState<"A" | "B" | "C">("C");
  const [degree, setDegree] = useState(2);
  const [coeffs, setCoeffs] = useState<number[]>([4, -3, 2, 0, 0]); // index = power of x
  const [passphrase, setPassphrase] = useState("");
  const [fingerprint, setFingerprint] = useState("");
  const [primeP, setPrimeP] = useState(61);
  const [primeQ, setPrimeQ] = useState(53);
  const [publicE, setPublicE] = useState(17);
  const [message, setMessage] = useState(65);
  const [answer, setAnswer] = useState("");
  const [showAnswer, setShowAnswer] = useState(false);
  const [shift, setShift] = useState(3);
  const [hint, setHint] = useState("");
  const [balance, setBalance] = useState(100);
  const [status, setStatus] = useState<"ACTIVE" | "PAUSED">("PAUSED");
  const [infoSlug, setInfoSlug] = useState("");
  const [factsSlug, setFactsSlug] = useState("");

  const walletsQuery = useQuery({
    queryKey: ["mathswallet-admin-wallets"],
    queryFn: () => mathsWalletAPI.adminGetWallets(),
    enabled: !!flagEnabled,
  });
  const pagesQuery = useQuery({
    queryKey: ["mathswallet-pages", "ALL"],
    queryFn: () => mathsWalletAPI.getPages({}),
    enabled: !!flagEnabled,
  });

  const existing: TMathsWallet | undefined = (walletsQuery.data?.data as TMathsWallet[] | undefined)?.find(
    (w) => w.slug === params.slug,
  );
  const cap: number | undefined = walletsQuery.data?.meta?.maxPayoutSats;

  useEffect(() => {
    if (!existing) return;
    setTitle(existing.title);
    setScheme(existing.scheme);
    setNetwork(existing.network);
    setHint(existing.hint);
    setBalance(existing.balanceSats || 100);
    setInfoSlug(existing.infoSlug);
    setFactsSlug(existing.factsSlug);
  }, [existing?.id]); // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    let cancelled = false;
    if (normalisePhrase(passphrase).length < 3) {
      setFingerprint("");
      return;
    }
    brainwalletHashes(passphrase)
      .then((h) => !cancelled && setFingerprint(h.fingerprint))
      .catch(() => !cancelled && setFingerprint(""));
    return () => {
      cancelled = true;
    };
  }, [passphrase]);

  const save = useMutation({
    mutationFn: mathsWalletAPI.adminPutWallet,
    onSuccess: (res: { message: string }) => {
      showCardNotification({ type: "success", message: res.message });
      setTimeout(() => hideCardNotification(), 4000);
      queryClient.invalidateQueries({ queryKey: ["mathswallet-admin-wallets"] });
      queryClient.invalidateQueries({ queryKey: ["mathswallet-wallets"] });
      setAnswer("");
      navigate("/a/maths-wallets");
    },
    onError: (e: Error) => {
      showCardNotification({ type: "error", message: e.message });
      setTimeout(() => hideCardNotification(), 7000);
    },
  });

  if (flagEnabled === undefined) return null;
  if (!flagEnabled) return <PageNotFound />;

  const pages: TMathsWalletPage[] = pagesQuery.data?.data ?? [];
  const letters = answer.toUpperCase().replace(/[^A-Z]/g, "");
  const isInt = (v: number) => Number.isInteger(v);
  const pythOk =
    [sideA, sideB, sideC].every((v) => isInt(v) && v >= 1 && v <= 100000) && sideA * sideA + sideB * sideB === sideC * sideC;
  const usedCoeffs = coeffs.slice(0, degree + 1);
  const polyOk =
    usedCoeffs.every((c) => isInt(c) && c >= -1000 && c <= 1000) && usedCoeffs[degree] !== 0;
  const caesarOk = letters.length >= 3 && shift >= 1 && shift <= 25;
  const phraseLen = normalisePhrase(passphrase).length;
  const brainOk = phraseLen >= 3 && phraseLen <= 100 && fingerprint !== "";
  const rsa = rsaPuzzle(primeP, primeQ, publicE, message);
  const rsaOk = !!rsa.clue;
  const puzzleOk = {
    CAESAR: caesarOk,
    PYTHAGORAS: pythOk,
    POLYNOMIAL: polyOk,
    BRAINWALLET: brainOk,
    RSA: rsaOk,
  }[scheme];
  const cluePreview = {
    CAESAR: answer ? caesarEncrypt(answer, shift) : "…",
    PYTHAGORAS: pythagorasClue(sideA, sideB, sideC, hiddenSide),
    POLYNOMIAL: polynomialClue(usedCoeffs),
    BRAINWALLET: fingerprint ? brainwalletClue(fingerprint) : "…",
    RSA: rsa.clue ?? "…",
  }[scheme];
  const answerPreview =
    scheme === "PYTHAGORAS"
      ? { A: sideA, B: sideB, C: sideC }[hiddenSide]
      : scheme === "POLYNOMIAL"
        ? evalPolynomial(usedCoeffs, 6)
        : null;
  const formula = usedCoeffs
    .map((c, p) => ({ c, p }))
    .reverse()
    .filter(({ c }) => c !== 0)
    .map(({ c, p }, i) => {
      const sign = c < 0 ? (i === 0 ? "−" : " − ") : i === 0 ? "" : " + ";
      const abs = Math.abs(c);
      const coef = abs === 1 && p > 0 ? "" : String(abs);
      const x = p === 0 ? "" : p === 1 ? "x" : `x${["", "", "²", "³", "⁴"][p]}`;
      return `${sign}${coef}${x}`;
    })
    .join("") || "0";
  const slugOk = SLUG_RE.test(slug) && slug.length <= 80;
  const canSave = slugOk && title.trim() && puzzleOk && balance >= 0 && !save.isPending;
  const prizeNote =
    cap !== undefined && balance > cap ? ` (the winner gets ${cap}: the prize cap)` : "";

  const pageSelect = (value: string, onChange: (v: string) => void, kind: string) => (
    <select className={inputCls} value={value} onChange={(e) => onChange(e.target.value)}>
      <option value="">(none)</option>
      {pages
        .filter((p) => p.kind === kind)
        .map((p) => (
          <option key={p.slug} value={p.slug}>
            {p.title} ({p.slug})
          </option>
        ))}
    </select>
  );

  return (
    <div className="w-full max-w-3xl mx-auto px-2 sm:px-4 py-4">
      <Link
        to="/a/maths-wallets"
        className="inline-flex items-center gap-1 text-sm text-(--muted-foreground) hover:text-(--foreground) mb-4"
      >
        <ArrowLeft className="h-4 w-4" /> Maths Wallets content
      </Link>
      <h1 className="text-2xl font-bold text-(--foreground) mb-1">
        {isNew ? `New ${SCHEME_NAMES[scheme]} wallet` : `New puzzle for: ${existing?.title ?? slug}`}
      </h1>
      <p className="text-sm text-(--muted-foreground) mb-6">
        {isNew
          ? `Level ${SCHEME_LEVEL[scheme]} · ${SCHEME_NAMES[scheme]}. The answer is never stored, only its fingerprint, so note it somewhere safe.`
          : "The old answer can't be shown (only its fingerprint is kept). Saving sets a brand-new puzzle and clears the old crack."}
      </p>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <label className="flex flex-col gap-1 text-sm">
          Title
          <input className={inputCls} value={title} placeholder="Caesar's Pocket" onChange={(e) => setTitle(e.target.value)} />
        </label>
        <label className="flex flex-col gap-1 text-sm">
          Slug (wallet address){!isNew && " — fixed"}
          <input
            className={inputCls + " font-mono"}
            value={slug}
            disabled={!isNew}
            placeholder="caesar-1"
            onChange={(e) => setSlug(e.target.value.toLowerCase())}
          />
          {slug && !slugOk && <span className="text-xs text-(--error)">Lowercase letters, numbers and single hyphens.</span>}
        </label>

        <label className="flex flex-col gap-1 text-sm md:col-span-2">
          Wallet type
          <select
            className={inputCls}
            value={scheme}
            onChange={(e) => setScheme(e.target.value as TMathsWalletScheme)}
          >
            <option value="CAESAR">Level 1 · Caesar cipher: find the hidden words</option>
            <option value="PYTHAGORAS">Level 1 · Pythagoras: find the missing side of a right triangle</option>
            <option value="POLYNOMIAL">Level 1 · Polynomial chain: find the next term, f(6)</option>
            <option value="BRAINWALLET">Level 2 · Brainwallet: guess the weak passphrase</option>
            <option value="RSA">Level 2 · Small RSA: factor n and decrypt the message</option>
          </select>
        </label>

        {scheme === "CAESAR" && (
          <>
            <label className="flex flex-col gap-1 text-sm md:col-span-2">
              Secret answer (players must find this)
              <div className="flex gap-2">
                <input
                  className={inputCls + " font-mono uppercase"}
                  type={showAnswer ? "text" : "password"}
                  autoComplete="off"
                  value={answer}
                  placeholder="DONT TRUST VERIFY"
                  onChange={(e) => setAnswer(e.target.value)}
                />
                <button
                  type="button"
                  className="rounded-md border border-(--border) px-3"
                  onClick={() => setShowAnswer((v) => !v)}
                  aria-label={showAnswer ? "Hide answer" : "Show answer"}
                >
                  {showAnswer ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
                </button>
              </div>
              <span className="text-xs text-(--muted-foreground)">
                Only letters count when checking answers ({letters.length} letters). Spaces and punctuation are kept in the clue.
              </span>
            </label>

            <label className="flex flex-col gap-1 text-sm">
              Shift k (1–25)
              <input
                className={inputCls}
                type="number"
                min={1}
                max={25}
                value={shift}
                onChange={(e) => setShift(Number(e.target.value))}
              />
            </label>
          </>
        )}

        {scheme === "PYTHAGORAS" && (
          <>
            {(
              [
                ["Leg a", sideA, setSideA],
                ["Leg b", sideB, setSideB],
                ["Hypotenuse c", sideC, setSideC],
              ] as [string, number, (v: number) => void][]
            ).map(([label, value, set]) => (
              <label key={label} className="flex flex-col gap-1 text-sm">
                {label}
                <input className={inputCls} type="number" min={1} value={value} onChange={(e) => set(Number(e.target.value))} />
              </label>
            ))}
            <label className="flex flex-col gap-1 text-sm">
              Side players must find
              <select
                className={inputCls}
                value={hiddenSide}
                onChange={(e) => setHiddenSide(e.target.value as "A" | "B" | "C")}
              >
                <option value="C">Hypotenuse c</option>
                <option value="A">Leg a</option>
                <option value="B">Leg b</option>
              </select>
            </label>
            <p className={`text-xs md:col-span-2 ${pythOk ? "text-(--muted-foreground)" : "text-(--error)"}`}>
              {pythOk
                ? `✓ ${sideA}² + ${sideB}² = ${sideC}² (${sideA * sideA} + ${sideB * sideB} = ${sideC * sideC}). Answer: ${answerPreview}`
                : `${sideA}² + ${sideB}² = ${sideA * sideA + sideB * sideB}, but ${sideC}² = ${sideC * sideC}. Try a triple like 3-4-5, 5-12-13, 8-15-17 or 20-21-29.`}
            </p>
          </>
        )}

        {scheme === "POLYNOMIAL" && (
          <>
            <label className="flex flex-col gap-1 text-sm md:col-span-2">
              Degree (highest power of x)
              <select className={inputCls} value={degree} onChange={(e) => setDegree(Number(e.target.value))}>
                {[1, 2, 3, 4].map((d) => (
                  <option key={d} value={d}>
                    {d}
                  </option>
                ))}
              </select>
            </label>
            <div className="md:col-span-2 grid grid-cols-2 sm:grid-cols-5 gap-2">
              {Array.from({ length: degree + 1 }, (_, i) => degree - i).map((p) => (
                <label key={p} className="flex flex-col gap-1 text-sm">
                  {p === 0 ? "Constant" : p === 1 ? "x" : `x${["", "", "²", "³", "⁴"][p]}`}
                  <input
                    className={inputCls}
                    type="number"
                    min={-1000}
                    max={1000}
                    value={coeffs[p]}
                    onChange={(e) =>
                      setCoeffs((prev) => prev.map((c, i) => (i === p ? Number(e.target.value) : c)))
                    }
                  />
                </label>
              ))}
            </div>
            <p className={`text-xs md:col-span-2 ${polyOk ? "text-(--muted-foreground)" : "text-(--error)"}`}>
              {polyOk
                ? `f(x) = ${formula}. Answer: f(6) = ${answerPreview}`
                : "Each coefficient must be a whole number from −1000 to 1000, and the highest power can't be 0."}
            </p>
          </>
        )}

        {scheme === "BRAINWALLET" && (
          <>
            <label className="flex flex-col gap-1 text-sm md:col-span-2">
              Weak passphrase (players must guess this)
              <div className="flex gap-2">
                <input
                  className={inputCls + " font-mono"}
                  type={showAnswer ? "text" : "password"}
                  autoComplete="off"
                  value={passphrase}
                  placeholder="to the moon"
                  onChange={(e) => setPassphrase(e.target.value)}
                />
                <button
                  type="button"
                  className="rounded-md border border-(--border) px-3"
                  onClick={() => setShowAnswer((v) => !v)}
                  aria-label={showAnswer ? "Hide passphrase" : "Show passphrase"}
                >
                  {showAnswer ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
                </button>
              </div>
              <span className="text-xs text-(--muted-foreground)">
                Case and extra spaces are ignored. Make it guessable from your hint: a famous saying, a slogan, a
                dictionary word. That's the lesson.
              </span>
            </label>
          </>
        )}

        {scheme === "RSA" && (
          <>
            {(
              [
                ["Prime p", primeP, setPrimeP],
                ["Prime q", primeQ, setPrimeQ],
                ["Public exponent e (0 = 65537)", publicE, setPublicE],
                ["Secret message m (the key)", message, setMessage],
              ] as [string, number, (v: number) => void][]
            ).map(([label, value, set]) => (
              <label key={label} className="flex flex-col gap-1 text-sm">
                {label}
                <input className={inputCls} type="number" min={0} value={value} onChange={(e) => set(Number(e.target.value))} />
              </label>
            ))}
            <p className={`text-xs md:col-span-2 ${rsaOk ? "text-(--muted-foreground)" : "text-(--error)"}`}>
              {rsaOk
                ? `✓ n = ${(BigInt(primeP) * BigInt(primeQ)).toString()}. Players factor n, find d = e⁻¹ mod φ(n), then m = cᵈ mod n. Answer: ${message}`
                : rsa.error}
            </p>
          </>
        )}

        <div className="flex flex-col gap-1 text-sm md:col-span-2">
          Clue players will see
          <div className="md:col-span-2 rounded-md border border-(--border) bg-(--muted) px-3 py-2 font-mono min-h-[2.4rem] break-all">
            {cluePreview}
          </div>
        </div>

        <label className="flex flex-col gap-1 text-sm md:col-span-2">
          Hint (optional, Markdown)
          <input
            className={inputCls}
            value={hint}
            placeholder={
              scheme === "CAESAR"
                ? "Julius liked the number of sides on a triangle."
                : scheme === "PYTHAGORAS"
                  ? "Square the sides you know."
                  : scheme === "POLYNOMIAL"
                    ? "Subtract each term from the next, then do it again."
                    : scheme === "BRAINWALLET"
                      ? "A three-word Bitcoin meme, all lowercase."
                      : "n is small. Try dividing it by primes."
            }
            onChange={(e) => setHint(e.target.value)}
          />
        </label>

        <label className="flex flex-col gap-1 text-sm">
          Balance (sats){prizeNote}
          <input
            className={inputCls}
            type="number"
            min={0}
            value={balance}
            onChange={(e) => setBalance(Number(e.target.value))}
          />
        </label>
        <label className="flex flex-col gap-1 text-sm">
          Network shown to players
          <select
            className={inputCls}
            value={network}
            onChange={(e) => setNetwork(e.target.value as "LIGHTNING" | "MAINCHAIN")}
          >
            <option value="LIGHTNING">Lightning</option>
            <option value="MAINCHAIN">Main chain</option>
          </select>
        </label>

        <label className="flex flex-col gap-1 text-sm">
          Maths facts page (shown before play)
          {pageSelect(factsSlug, setFactsSlug, "FACTS")}
        </label>
        <label className="flex flex-col gap-1 text-sm">
          Wallet info page
          {pageSelect(infoSlug, setInfoSlug, "WALLET_INFO")}
        </label>

        <label className="flex flex-col gap-1 text-sm">
          Open for cracking?
          <select className={inputCls} value={status} onChange={(e) => setStatus(e.target.value as "ACTIVE" | "PAUSED")}>
            <option value="PAUSED">Not yet (paused)</option>
            <option value="ACTIVE">Yes, open now</option>
          </select>
        </label>
      </div>

      <div className="flex justify-end mt-6">
        <Button
          type="button"
          className="w-full sm:w-48"
          disabled={!canSave}
          onClick={() =>
            save.mutate({
              slug,
              title: title.trim(),
              level: SCHEME_LEVEL[scheme],
              scheme,
              network,
              ...(scheme === "CAESAR" ? { answer, shift } : {}),
              ...(scheme === "PYTHAGORAS" ? { sideA, sideB, sideC, hiddenSide } : {}),
              ...(scheme === "POLYNOMIAL" ? { coefficients: usedCoeffs } : {}),
              ...(scheme === "BRAINWALLET" ? { passphrase } : {}),
              ...(scheme === "RSA" ? { primeP, primeQ, publicE, message } : {}),
              hint: hint.trim(),
              balanceSats: balance,
              status,
              infoSlug,
              factsSlug,
            })
          }
        >
          {save.isPending ? <Loader2 className="h-4 w-4 animate-spin" /> : isNew ? "Create wallet" : "Set new puzzle"}
        </Button>
      </div>
    </div>
  );
};
