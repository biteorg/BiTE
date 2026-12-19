import React, { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useFeatureFlagEnabled } from "@posthog/react";
import { ArrowLeft, Eye, EyeOff, Loader2 } from "lucide-react";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import { useNotificationStore } from "../../../stores/notification";
import {
  caesarEncrypt,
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
    setNetwork(existing.network);
    setHint(existing.hint);
    setBalance(existing.balanceSats || 100);
    setInfoSlug(existing.infoSlug);
    setFactsSlug(existing.factsSlug);
  }, [existing?.id]); // eslint-disable-line react-hooks/exhaustive-deps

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
  const slugOk = SLUG_RE.test(slug) && slug.length <= 80;
  const canSave =
    slugOk && title.trim() && letters.length >= 3 && shift >= 1 && shift <= 25 && balance >= 0 && !save.isPending;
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
        {isNew ? "New Caesar wallet" : `New puzzle for: ${existing?.title ?? slug}`}
      </h1>
      <p className="text-sm text-(--muted-foreground) mb-6">
        {isNew
          ? "Level 1 · Caesar cipher. The answer is never stored, only its fingerprint, so write it down somewhere safe."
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
        <div className="flex flex-col gap-1 text-sm">
          Clue players will see
          <div className="rounded-md border border-(--border) bg-(--muted) px-3 py-2 font-mono min-h-[2.4rem] break-all">
            {answer ? caesarEncrypt(answer, shift) : "…"}
          </div>
        </div>

        <label className="flex flex-col gap-1 text-sm md:col-span-2">
          Hint (optional, Markdown)
          <input
            className={inputCls}
            value={hint}
            placeholder="Julius liked the number of sides on a triangle."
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
              level: 1,
              scheme: "CAESAR",
              network,
              answer,
              shift,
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
