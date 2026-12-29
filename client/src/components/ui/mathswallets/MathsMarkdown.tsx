import React from "react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import remarkMath from "remark-math";
import rehypeKatex from "rehype-katex";
import { Link } from "react-router-dom";
import { useWalletBase, walletHref } from "../../../utils/walletApp";
import { usePostHog } from "@posthog/react";
import "katex/dist/katex.min.css";
import { mathsWalletAPI } from "../../../api/mathsWallet";

interface MathsMarkdownProps {
  markdown: string;
  /** Slug of the page being shown, sent with link-click analytics. */
  pageSlug?: string;
}

/**
 * Renders Maths Wallets Markdown: GitHub tables, $inline$ and $$block$$ maths
 * (KaTeX). Raw HTML is not rendered. Links starting with "/" stay inside the
 * app; other links open in a new tab and are counted in PostHog.
 */
export const MathsMarkdown: React.FC<MathsMarkdownProps> = ({
  markdown,
  pageSlug,
}) => {
  const posthog = usePostHog();
  const base = useWalletBase();

  return (
    <div className="text-(--foreground) leading-relaxed space-y-4 break-words">
      <ReactMarkdown
        remarkPlugins={[remarkGfm, remarkMath]}
        rehypePlugins={[rehypeKatex]}
        components={{
          h1: (p) => <h1 className="text-2xl font-bold mt-6" {...p} />,
          h2: (p) => <h2 className="text-xl font-semibold mt-6" {...p} />,
          h3: (p) => <h3 className="text-lg font-semibold mt-4" {...p} />,
          ul: (p) => <ul className="list-disc pl-6 space-y-1" {...p} />,
          ol: (p) => <ol className="list-decimal pl-6 space-y-1" {...p} />,
          blockquote: (p) => (
            <blockquote
              className="border-l-4 border-(--primary) pl-4 italic text-(--muted-foreground)"
              {...p}
            />
          ),
          code: (p) => (
            <code className="rounded bg-(--muted) px-1 py-0.5 text-sm" {...p} />
          ),
          pre: (p) => (
            <pre className="overflow-x-auto rounded-md bg-(--muted) p-3 text-sm" {...p} />
          ),
          table: (p) => (
            <div className="overflow-x-auto">
              <table className="min-w-full border border-(--border) text-sm" {...p} />
            </div>
          ),
          th: (p) => (
            <th className="border border-(--border) bg-(--muted) px-3 py-2 text-left" {...p} />
          ),
          td: (p) => <td className="border border-(--border) px-3 py-2" {...p} />,
          img: ({ alt, ...p }) => (
            <img
              alt={alt ?? ""}
              loading="lazy"
              className="max-w-full sm:max-w-xs rounded-md border border-(--border)"
              {...p}
            />
          ),
          a: ({ href = "", children }) => {
            if (href.startsWith("/")) {
              return (
                <Link to={walletHref(href, base)} className="text-(--primary) underline">
                  {children}
                </Link>
              );
            }
            return (
              <a
                href={href}
                target="_blank"
                rel="noopener noreferrer"
                className="text-(--primary) underline"
                onClick={() => {
                  posthog?.capture("maths_wallets_link_click", {
                    href,
                    pageSlug,
                  });
                  // Count it on BiTE too (only on real pages, not the editor preview).
                  if (pageSlug) {
                    mathsWalletAPI.recordLinkClick({ href, pageSlug }).catch(() => undefined);
                  }
                }}
              >
                {children}
              </a>
            );
          },
        }}
      >
        {markdown}
      </ReactMarkdown>
    </div>
  );
};
