import React from "react";
import { Navigate, Route, Routes, useParams } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { mathsWalletAPI } from "../api/mathsWallet";
import type { TMathsWallet } from "../types/mathsWallet";
import { WalletAppLayout } from "../components/layout/WalletAppLayout";
import { MathsWikiPage } from "../components/pages/mathswallets/MathsWikiPage";
import { MathsWalletPlayPage } from "../components/pages/mathswallets/MathsWalletPlayPage";
import { HubWalletPage } from "../components/pages/mathswallets/HubWalletPage";
import { SeedWalletPage } from "../components/pages/mathswallets/SeedWalletPage";
import { HashWalletPage, LatticeWalletPage } from "../components/pages/mathswallets/PQWalletPage";
import { PageNotFound } from "../components/pages/common/PageNotFound";

/** /app/puzzle/<maths>: a puzzle wallet app opens the player's wallet of that maths. */
const PuzzleApp: React.FC = () => {
  const { scheme = "" } = useParams();
  const { data, isPending, isError, error } = useQuery({
    queryKey: ["mathswallet-wallets"],
    queryFn: () => mathsWalletAPI.getWallets(),
  });
  if (isPending) return <p className="p-4 text-(--muted-foreground)">Loading wallet…</p>;
  if (isError) return <p className="p-4 text-(--muted-foreground)">{(error as Error).message}</p>;
  const wallets: TMathsWallet[] = data?.data ?? [];
  const wallet = wallets.find((w) => w.scheme.toLowerCase() === scheme.toLowerCase());
  if (!wallet) return <PageNotFound />;
  return <Navigate to={`/app/w/${wallet.slug}`} replace />;
};

/** /app/...: the Android wallet apps. Same pages, mounted under /app. */
export const WalletAppRoutes: React.FC = () => (
  <WalletAppLayout>
    <Routes>
      <Route path="w/:slug" element={<MathsWalletPlayPage />} />
      <Route path="puzzle/:scheme" element={<PuzzleApp />} />
      <Route path="hub" element={<HubWalletPage />} />
      <Route path="seed" element={<SeedWalletPage />} />
      <Route path="lattice" element={<LatticeWalletPage />} />
      <Route path="hash" element={<HashWalletPage />} />
      <Route path="wiki/:slug" element={<MathsWikiPage />} />
      <Route path="*" element={<PageNotFound />} />
    </Routes>
  </WalletAppLayout>
);
