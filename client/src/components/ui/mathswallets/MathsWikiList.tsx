import React from "react";
import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import { useWalletBase } from "../../../utils/walletApp";
import {
  MATHS_LEVEL_NAMES,
  type TMathsWalletPage,
} from "../../../types/mathsWallet";

/** Wiki pages grouped by level, foundations first. */
export const MathsWikiList: React.FC = () => {
  const base = useWalletBase();
  const { data, isPending, isError } = useQuery({
    queryKey: ["mathswallet-pages", "WIKI"],
    queryFn: () => mathsWalletAPI.getPages({ kind: "WIKI" }),
  });

  if (isPending) {
    return <p className="text-sm text-(--muted-foreground)">Loading wiki…</p>;
  }
  if (isError) {
    return <p className="text-sm text-(--muted-foreground)">Wiki unavailable right now.</p>;
  }

  const pages: TMathsWalletPage[] = data?.data ?? [];
  if (pages.length === 0) {
    return <p className="text-sm text-(--muted-foreground)">Wiki pages coming soon.</p>;
  }

  const levels = [...new Set(pages.map((p) => p.level))].sort((a, b) => a - b);

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      {levels.map((level) => (
        <div key={level} className="rounded-(--radius) border border-(--border) bg-(--card) p-4">
          <p className="text-xs uppercase tracking-wide text-(--muted-foreground) mb-2">
            Level {level} · {MATHS_LEVEL_NAMES[level]}
          </p>
          <ul className="space-y-1">
            {pages
              .filter((p) => p.level === level)
              .map((p) => (
                <li key={p.slug}>
                  <Link
                    to={`${base}/wiki/${p.slug}`}
                    className="text-(--primary) hover:underline"
                  >
                    {p.title}
                  </Link>
                </li>
              ))}
          </ul>
        </div>
      ))}
    </div>
  );
};
