import React from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { useFeatureFlagEnabled } from "@posthog/react";
import { ArrowLeft } from "lucide-react";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import {
  MATHS_LEVEL_NAMES,
  splitBuildsOn,
  type TMathsWalletPage,
} from "../../../types/mathsWallet";
import { MathsMarkdown } from "../../ui/mathswallets/MathsMarkdown";
import { PageNotFound } from "../common/PageNotFound";
import { SITE_BASE, useWalletBase } from "../../../utils/walletApp";

const Chips: React.FC<{ label: string; pages: TMathsWalletPage[] }> = ({
  label,
  pages,
}) => {
  const base = useWalletBase();
  return pages.length === 0 ? null : (
    <div className="flex flex-wrap items-center gap-2 text-sm">
      <span className="text-(--muted-foreground)">{label}</span>
      {pages.map((p) => (
        <Link
          key={p.slug}
          to={`${base}/wiki/${p.slug}`}
          className="rounded-full bg-(--primary)/10 px-3 py-1 text-(--primary) hover:underline"
        >
          {p.title}
        </Link>
      ))}
    </div>
  );
};

export const MathsWikiPage: React.FC = () => {
  const flagEnabled = useFeatureFlagEnabled("maths-wallets");
  const base = useWalletBase();
  const navigate = useNavigate();
  const { slug = "" } = useParams();

  const pageQuery = useQuery({
    queryKey: ["mathswallet-page", slug],
    queryFn: () => mathsWalletAPI.getPage({ slug }),
    enabled: !!flagEnabled && !!slug,
  });
  const listQuery = useQuery({
    queryKey: ["mathswallet-pages", "WIKI"],
    queryFn: () => mathsWalletAPI.getPages({ kind: "WIKI" }),
    enabled: !!flagEnabled,
  });

  if (flagEnabled === undefined) return null;
  if (!flagEnabled) return <PageNotFound />;

  const page: TMathsWalletPage | undefined = pageQuery.data?.data;
  const all: TMathsWalletPage[] = listQuery.data?.data ?? [];
  const bySlug = new Map(all.map((p) => [p.slug, p]));
  const buildsOn = splitBuildsOn(page?.buildsOn)
    .map((s) => bySlug.get(s))
    .filter((p): p is TMathsWalletPage => !!p);
  const leadsTo = all.filter((p) => splitBuildsOn(p.buildsOn).includes(slug));

  return (
    <div className="w-full max-w-3xl mx-auto px-2 sm:px-4 py-4">
      {base === SITE_BASE ? (
        <Link
          to="/u/maths-wallets"
          className="inline-flex items-center gap-1 text-sm text-(--muted-foreground) hover:text-(--foreground) mb-4"
        >
          <ArrowLeft className="h-4 w-4" /> Maths Wallets
        </Link>
      ) : (
        <button
          type="button"
          onClick={() => navigate(-1)}
          className="inline-flex items-center gap-1 text-sm text-(--muted-foreground) hover:text-(--foreground) mb-4"
        >
          <ArrowLeft className="h-4 w-4" /> Back
        </button>
      )}

      {pageQuery.isPending && <p className="text-(--muted-foreground)">Loading…</p>}
      {pageQuery.isError && (
        <p className="text-(--muted-foreground)">
          {(pageQuery.error as Error).message}
        </p>
      )}

      {page && (
        <article className="flex flex-col gap-4">
          <div>
            <p className="text-xs uppercase tracking-wide text-(--muted-foreground)">
              Level {page.level} · {MATHS_LEVEL_NAMES[page.level]}
            </p>
            <h1 className="text-2xl font-bold text-(--foreground)">{page.title}</h1>
          </div>
          <Chips label="Builds on:" pages={buildsOn} />
          <MathsMarkdown markdown={page.bodyMarkdown ?? ""} pageSlug={page.slug} />
          <div className="border-t border-(--border) pt-4">
            <Chips label="Leads to:" pages={leadsTo} />
          </div>
        </article>
      )}
    </div>
  );
};
