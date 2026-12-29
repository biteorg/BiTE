import React from "react";
import { Route, Routes } from "react-router-dom";
import { WalletAppLayout } from "../components/layout/WalletAppLayout";
import { MathsWikiPage } from "../components/pages/mathswallets/MathsWikiPage";
import { MathsWalletPlayPage } from "../components/pages/mathswallets/MathsWalletPlayPage";
import { HubWalletPage } from "../components/pages/mathswallets/HubWalletPage";
import { SeedWalletPage } from "../components/pages/mathswallets/SeedWalletPage";
import { HashWalletPage, LatticeWalletPage } from "../components/pages/mathswallets/PQWalletPage";
import { PageNotFound } from "../components/pages/common/PageNotFound";

/** /app/...: the Android wallet apps. Same pages, mounted under /app. */
export const WalletAppRoutes: React.FC = () => (
  <WalletAppLayout>
    <Routes>
      <Route path="w/:slug" element={<MathsWalletPlayPage />} />
      <Route path="hub" element={<HubWalletPage />} />
      <Route path="seed" element={<SeedWalletPage />} />
      <Route path="lattice" element={<LatticeWalletPage />} />
      <Route path="hash" element={<HashWalletPage />} />
      <Route path="wiki/:slug" element={<MathsWikiPage />} />
      <Route path="*" element={<PageNotFound />} />
    </Routes>
  </WalletAppLayout>
);
