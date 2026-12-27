import React, { useRef, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { Upload } from "lucide-react";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import type { TMathsWalletPageKind, TPutMathsWalletPage } from "../../../types/mathsWallet";

const KINDS: TMathsWalletPageKind[] = ["WIKI", "WALLET_INFO", "FACTS"];
const SLUG_RE = /^[a-z0-9]+(-[a-z0-9]+)*$/;

type Row = { slug: string; title: string; exists: boolean; result?: string; ok?: boolean };

/** Reads a content-pack JSON file and saves its pages one at a time. Existing pages are skipped unless "overwrite" is ticked. */
export const ImportContentPack: React.FC<{ existingSlugs: string[] }> = ({ existingSlugs }) => {
  const queryClient = useQueryClient();
  const fileRef = useRef<HTMLInputElement>(null);
  const [pages, setPages] = useState<TPutMathsWalletPage[]>([]);
  const [rows, setRows] = useState<Row[]>([]);
  const [error, setError] = useState("");
  const [overwrite, setOverwrite] = useState(false);
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState(false);

  const onFile = async (file: File) => {
    setError("");
    setDone(false);
    try {
      const pack = JSON.parse(await file.text());
      if (pack?.format !== "bite-maths-wallets-content-pack" || !Array.isArray(pack.pages)) {
        throw new Error("This isn't a Maths Wallets content pack.");
      }
      const parsed: TPutMathsWalletPage[] = pack.pages.map((p: TPutMathsWalletPage, i: number) => {
        if (!SLUG_RE.test(p.slug ?? "")) throw new Error(`Page ${i + 1}: bad slug "${p.slug}"`);
        if (!KINDS.includes(p.kind)) throw new Error(`${p.slug}: bad type "${p.kind}"`);
        if (!p.title || typeof p.bodyMarkdown !== "string") throw new Error(`${p.slug}: missing title or body`);
        if (!(p.level >= 0 && p.level <= 4)) throw new Error(`${p.slug}: level must be 0–4`);
        return {
          slug: p.slug,
          kind: p.kind,
          title: p.title,
          level: p.level,
          buildsOn: Array.isArray(p.buildsOn) ? p.buildsOn : [],
          bodyMarkdown: p.bodyMarkdown,
        };
      });
      setPages(parsed);
      setRows(parsed.map((p) => ({ slug: p.slug, title: p.title, exists: existingSlugs.includes(p.slug) })));
    } catch (e) {
      setPages([]);
      setRows([]);
      setError((e as Error).message);
    }
  };

  const run = async () => {
    setBusy(true);
    const next = [...rows];
    for (let i = 0; i < pages.length; i++) {
      if (next[i].exists && !overwrite) {
        next[i] = { ...next[i], result: "skipped (already exists)", ok: true };
      } else {
        try {
          await mathsWalletAPI.putPage(pages[i]);
          next[i] = { ...next[i], result: next[i].exists ? "overwritten" : "created", ok: true };
        } catch (e) {
          next[i] = { ...next[i], result: (e as Error).message, ok: false };
        }
      }
      setRows([...next]);
    }
    setBusy(false);
    setDone(true);
    queryClient.invalidateQueries({ queryKey: ["mathswallet-pages"] });
  };

  const toCreate = rows.filter((r) => !r.exists).length;
  const existing = rows.length - toCreate;

  return (
    <div className="mb-6 rounded-(--radius) border border-(--border) bg-(--card) p-4 flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-3">
        <button
          type="button"
          onClick={() => fileRef.current?.click()}
          disabled={busy}
          className="inline-flex items-center gap-2 rounded-md border border-(--border) px-4 py-2 text-sm font-medium hover:bg-(--muted) disabled:opacity-50"
        >
          <Upload className="h-4 w-4" /> Import content pack
        </button>
        <span className="text-sm text-(--muted-foreground)">Load many pages at once from a .json pack. You can edit them afterwards.</span>
        <input
          ref={fileRef}
          type="file"
          accept=".json,application/json"
          className="hidden"
          onChange={(e) => {
            const f = e.target.files?.[0];
            if (f) onFile(f);
            e.target.value = "";
          }}
        />
      </div>
      {error && <p className="text-sm text-(--error)">{error}</p>}
      {rows.length > 0 && (
        <>
          <p className="text-sm">
            {rows.length} pages in this pack: {toCreate} new, {existing} already on the site.
          </p>
          {existing > 0 && (
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" checked={overwrite} disabled={busy} onChange={(e) => setOverwrite(e.target.checked)} />
              Overwrite the {existing} existing page{existing === 1 ? "" : "s"} (otherwise they're skipped)
            </label>
          )}
          <ul className="text-sm max-h-64 overflow-y-auto flex flex-col gap-1">
            {rows.map((r) => (
              <li key={r.slug} className="flex flex-wrap gap-2">
                <span className="font-mono text-xs">{r.slug}</span>
                <span className="text-(--muted-foreground)">{r.title}</span>
                {r.exists && !r.result && <span className="text-xs text-(--muted-foreground)">(exists)</span>}
                {r.result && <span className={`text-xs ${r.ok ? "text-(--primary)" : "text-(--error)"}`}>{r.result}</span>}
              </li>
            ))}
          </ul>
          {!done && (
            <button
              type="button"
              onClick={run}
              disabled={busy}
              className="w-fit rounded-md bg-(--primary) px-4 py-2 text-sm font-medium text-(--primary-foreground) hover:bg-(--primary-hover) disabled:opacity-50"
            >
              {busy ? "Saving…" : `Save ${overwrite ? rows.length : toCreate} page${(overwrite ? rows.length : toCreate) === 1 ? "" : "s"}`}
            </button>
          )}
        </>
      )}
    </div>
  );
};
