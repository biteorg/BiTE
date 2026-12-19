import React, { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useFeatureFlagEnabled } from "@posthog/react";
import { ArrowLeft, Loader2 } from "lucide-react";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import { useNotificationStore } from "../../../stores/notification";
import {
  MATHS_KIND_NAMES,
  MATHS_LEVEL_NAMES,
  splitBuildsOn,
  type TMathsWalletPage,
  type TMathsWalletPageKind,
} from "../../../types/mathsWallet";
import { Button } from "../../ui/shared/Btn";
import { MathsMarkdown } from "../../ui/mathswallets/MathsMarkdown";
import { PageNotFound } from "../common/PageNotFound";

const SLUG_RE = /^[a-z0-9]+(-[a-z0-9]+)*$/;

const STARTER = `Write in **Markdown**.

- Inline maths: $a^2 + b^2 = c^2$
- Block maths:

$$
E(x) = (x + k) \\bmod 26
$$

- Link to another wiki page: [Modular arithmetic](/u/maths-wallets/wiki/modular-arithmetic)
- Outside link (clicks are counted): [Wikipedia](https://en.wikipedia.org/wiki/Caesar_cipher)
- Picture: ![Caption](https://upload.wikimedia.org/...)
`;

const inputCls =
  "w-full rounded-md border border-(--border) bg-(--background) px-3 py-2 text-sm " +
  "focus:outline-none focus:ring-2 focus:ring-(--ring)";

export const AdminMathsWalletEditor: React.FC = () => {
  const flagEnabled = useFeatureFlagEnabled("maths-wallets");
  const params = useParams();
  const isNew = !params.slug;
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const showCardNotification = useNotificationStore((s) => s.showCardNotification);
  const hideCardNotification = useNotificationStore((s) => s.hideCardNotification);

  const [slug, setSlug] = useState(params.slug ?? "");
  const [kind, setKind] = useState<TMathsWalletPageKind>("WIKI");
  const [title, setTitle] = useState("");
  const [level, setLevel] = useState(0);
  const [buildsOn, setBuildsOn] = useState("");
  const [body, setBody] = useState(isNew ? STARTER : "");

  const existing = useQuery({
    queryKey: ["mathswallet-page", params.slug],
    queryFn: () => mathsWalletAPI.getPage({ slug: params.slug! }),
    enabled: !!flagEnabled && !isNew,
  });

  useEffect(() => {
    const p: TMathsWalletPage | undefined = existing.data?.data;
    if (!p) return;
    setSlug(p.slug);
    setKind(p.kind);
    setTitle(p.title);
    setLevel(p.level);
    setBuildsOn(splitBuildsOn(p.buildsOn).join(", "));
    setBody(p.bodyMarkdown ?? "");
  }, [existing.data]);

  const notify = (type: "success" | "error", message: string) => {
    showCardNotification({ type, message });
    setTimeout(() => hideCardNotification(), type === "success" ? 4000 : 7000);
  };

  const save = useMutation({
    mutationFn: mathsWalletAPI.putPage,
    onSuccess: (response: any) => {
      notify("success", response.message);
      queryClient.invalidateQueries({ queryKey: ["mathswallet-pages"] });
      queryClient.invalidateQueries({ queryKey: ["mathswallet-page"] });
      if (isNew) navigate(`/a/maths-wallets/${slug}/edit`, { replace: true });
    },
    onError: (error: any) => notify("error", error.message),
  });

  if (flagEnabled === undefined) return null;
  if (!flagEnabled) return <PageNotFound />;

  const slugOk = SLUG_RE.test(slug) && slug.length <= 80;
  const canSave = slugOk && title.trim().length > 0 && !save.isPending;

  const onSave = () =>
    save.mutate({
      slug,
      kind,
      title: title.trim(),
      level,
      buildsOn: buildsOn
        .split(",")
        .map((s) => s.trim().toLowerCase())
        .filter(Boolean),
      bodyMarkdown: body,
    });

  return (
    <div className="w-full max-w-7xl mx-auto px-2 sm:px-4 py-4">
      <Link
        to="/a/maths-wallets"
        className="inline-flex items-center gap-1 text-sm text-(--muted-foreground) hover:text-(--foreground) mb-4"
      >
        <ArrowLeft className="h-4 w-4" /> All content
      </Link>
      <h1 className="text-2xl font-bold text-(--foreground) mb-4">
        {isNew ? "New page" : `Edit: ${title || slug}`}
      </h1>

      {!isNew && existing.isPending && <p className="text-(--muted-foreground)">Loading…</p>}
      {!isNew && existing.isError && (
        <p className="text-(--error)">{(existing.error as Error).message}</p>
      )}

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-4">
        <label className="flex flex-col gap-1 text-sm">
          Title
          <input className={inputCls} value={title} onChange={(e) => setTitle(e.target.value)} />
        </label>
        <label className="flex flex-col gap-1 text-sm">
          Slug (page address){!isNew && " — fixed after creation"}
          <input
            className={inputCls + " font-mono"}
            value={slug}
            disabled={!isNew}
            placeholder="caesar-cipher"
            onChange={(e) => setSlug(e.target.value.toLowerCase())}
          />
          {slug && !slugOk && (
            <span className="text-xs text-(--error)">
              Lowercase letters, numbers and single hyphens only.
            </span>
          )}
        </label>
        <label className="flex flex-col gap-1 text-sm">
          Type
          <select
            className={inputCls}
            value={kind}
            onChange={(e) => setKind(e.target.value as TMathsWalletPageKind)}
          >
            {Object.entries(MATHS_KIND_NAMES).map(([k, name]) => (
              <option key={k} value={k}>
                {name}
              </option>
            ))}
          </select>
        </label>
        <label className="flex flex-col gap-1 text-sm">
          Level
          <select
            className={inputCls}
            value={level}
            onChange={(e) => setLevel(Number(e.target.value))}
          >
            {Object.entries(MATHS_LEVEL_NAMES).map(([l, name]) => (
              <option key={l} value={l}>
                {l} · {name}
              </option>
            ))}
          </select>
        </label>
        <label className="flex flex-col gap-1 text-sm md:col-span-2">
          Builds on (slugs of other pages, comma-separated)
          <input
            className={inputCls + " font-mono"}
            value={buildsOn}
            placeholder="modular-arithmetic, alphabet-shifts"
            onChange={(e) => setBuildsOn(e.target.value)}
          />
        </label>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <label className="flex flex-col gap-1 text-sm">
          Markdown
          <textarea
            className={inputCls + " font-mono min-h-[60vh]"}
            value={body}
            onChange={(e) => setBody(e.target.value)}
          />
        </label>
        <div className="flex flex-col gap-1 text-sm">
          Preview
          <div className="min-h-[60vh] rounded-md border border-(--border) bg-(--card) p-4 overflow-auto">
            <MathsMarkdown markdown={body} />
          </div>
        </div>
      </div>

      <div className="flex justify-end mt-4">
        <Button type="button" className="w-full sm:w-40" disabled={!canSave} onClick={onSave}>
          {save.isPending ? (
            <>
              <Loader2 className="mr-2 h-4 w-4 animate-spin" /> Saving…
            </>
          ) : (
            "Save"
          )}
        </Button>
      </div>
    </div>
  );
};
