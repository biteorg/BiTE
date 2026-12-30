import React from "react";
import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { useFeatureFlagEnabled } from "@posthog/react";
import { Plus } from "lucide-react";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import {
  MATHS_KIND_NAMES,
  MATHS_LEVEL_NAMES,
  type TMathsWalletPage,
} from "../../../types/mathsWallet";
import { PageNotFound } from "../common/PageNotFound";
import { AdminWalletTable } from "../../ui/mathswallets/AdminWalletTable";
import { ImportContentPack } from "../../ui/mathswallets/ImportContentPack";
import { LaunchEmailCard } from "../../ui/mathswallets/LaunchEmailCard";

export const AdminMathsWalletsPage: React.FC = () => {
  const flagEnabled = useFeatureFlagEnabled("maths-wallets");
  const { data, isPending, isError, error } = useQuery({
    queryKey: ["mathswallet-pages", "ALL"],
    queryFn: () => mathsWalletAPI.getPages({}),
    enabled: !!flagEnabled,
  });

  if (flagEnabled === undefined) return null;
  if (!flagEnabled) return <PageNotFound />;

  const pages: TMathsWalletPage[] = data?.data ?? [];

  return (
    <div className="w-full max-w-5xl mx-auto px-2 sm:px-4 py-4">
      <h1 className="text-2xl font-bold text-(--foreground) mb-6">Maths Wallets</h1>
      <AdminWalletTable />
      <LaunchEmailCard />

      <div className="flex flex-wrap items-center justify-between gap-3 mb-4">
        <div>
          <h2 className="text-xl font-semibold text-(--foreground)">Content pages</h2>
          <p className="text-sm text-(--muted-foreground)">
            Wiki pages, wallet info pages and maths-facts screens, written in Markdown.
          </p>
        </div>
        <Link
          to="/a/maths-wallets/new"
          className="inline-flex items-center gap-2 rounded-md bg-(--primary) px-4 py-2
           text-sm font-medium text-(--primary-foreground) hover:bg-(--primary-hover)"
        >
          <Plus className="h-4 w-4" /> New page
        </Link>
      </div>

      {!isPending && !isError && <ImportContentPack existingSlugs={pages.map((p) => p.slug)} />}

      {isPending && <p className="text-(--muted-foreground)">Loading…</p>}
      {isError && <p className="text-(--error)">{(error as Error).message}</p>}
      {!isPending && !isError && pages.length === 0 && (
        <p className="text-(--muted-foreground)">No pages yet. Create the first one.</p>
      )}

      {pages.length > 0 && (
        <div className="overflow-x-auto rounded-(--radius) border border-(--border)">
          <table className="min-w-full text-sm">
            <thead className="bg-(--muted) text-left">
              <tr>
                <th className="px-3 py-2">Title</th>
                <th className="px-3 py-2">Type</th>
                <th className="px-3 py-2">Level</th>
                <th className="px-3 py-2">Slug</th>
                <th className="px-3 py-2">Updated</th>
              </tr>
            </thead>
            <tbody>
              {pages.map((p) => (
                <tr key={p.slug} className="border-t border-(--border)">
                  <td className="px-3 py-2">
                    <Link
                      to={`/a/maths-wallets/${p.slug}/edit`}
                      className="text-(--primary) hover:underline"
                    >
                      {p.title}
                    </Link>
                  </td>
                  <td className="px-3 py-2">{MATHS_KIND_NAMES[p.kind]}</td>
                  <td className="px-3 py-2">
                    {p.level} · {MATHS_LEVEL_NAMES[p.level]}
                  </td>
                  <td className="px-3 py-2 font-mono text-xs">{p.slug}</td>
                  <td className="px-3 py-2">{new Date(p.updatedAt).toLocaleString()}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
};
