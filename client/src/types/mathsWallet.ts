export type TMathsWalletPageKind = "WIKI" | "WALLET_INFO" | "FACTS";

export type TMathsWalletPage = {
  id: string;
  slug: string;
  kind: TMathsWalletPageKind;
  title: string;
  level: number;
  buildsOn: string;
  bodyMarkdown?: string;
  updatedByUserID: string;
  createdAt: string;
  updatedAt: string;
};

export type TPutMathsWalletPage = {
  slug: string;
  kind: TMathsWalletPageKind;
  title: string;
  level: number;
  buildsOn: string[];
  bodyMarkdown: string;
};

export const MATHS_LEVEL_NAMES: Record<number, string> = {
  0: "Foundations",
  1: "Dangerously Simple",
  2: "Somewhat Practical",
  3: "Current Standard",
  4: "Future Standard?",
};

export const MATHS_KIND_NAMES: Record<TMathsWalletPageKind, string> = {
  WIKI: "Maths wiki",
  WALLET_INFO: "Wallet info",
  FACTS: "Maths facts",
};

export const splitBuildsOn = (buildsOn?: string): string[] =>
  (buildsOn ?? "")
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);
