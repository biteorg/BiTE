import React, { Fragment } from "react";
import { Routes } from "react-router-dom";
import {
  FileQuestion,
  Gift,
  LayoutDashboard,
  Puzzle,
  Settings,
  Wallet,
  XCircle,
} from "lucide-react";
import { UserSatsRewardsPage } from "../components/pages/satsreward/UserSatsRewardsPage";

import type { TRoute } from "../types/routes";
import { renderRoutes } from "./renderRoutes";
import { DashboardLayout } from "../components/layout/Dashboard";
import { PageNotFound } from "../components/pages/common/PageNotFound";
import { UserQuizView } from "../components/pages/quiz/UserQuizView";
import { UserQuizAttempt } from "../components/pages/quiz/UserQuizAttempt";
import { UserQuizResultPage } from "../components/pages/quiz/UserQuizResultPage";
import { UserDashboard } from "../components/pages/quiz/UserDashboard";
import { ChessPuzzlesPage } from "../components/pages/chess/ChessPuzzlesPage";
import { UserCategoryCertificateQuizzes } from "../components/pages/categorycertificate/UserCategoryCertificateQuizzes";
import { SettingsPage } from "../components/pages/user/SettingsPage";
import { useFeatureFlagEnabled } from "@posthog/react";
import { MathsWalletsPage } from "../components/pages/mathswallets/MathsWalletsPage";
import { MathsWikiPage } from "../components/pages/mathswallets/MathsWikiPage";
import { MathsWalletPlayPage } from "../components/pages/mathswallets/MathsWalletPlayPage";
import { HubWalletPage } from "../components/pages/mathswallets/HubWalletPage";
import { SeedWalletPage } from "../components/pages/mathswallets/SeedWalletPage";
import { HashWalletPage, LatticeWalletPage } from "../components/pages/mathswallets/PQWalletPage";

export const UserRoutes: React.FC = () => {
  const isChessPuzzleEnabled = useFeatureFlagEnabled("chesspuzzle");
  const isMathsWalletsEnabled = useFeatureFlagEnabled("maths-wallets");

  const routes: TRoute = {
    title: "User",
    pages: [
      {
        title: "Dashboard",
        icon: <LayoutDashboard className="h-5 w-5" />,
        path: "/u/dashboard",
        showInSidebar: true,
        element: <UserDashboard />,
      },
      {
        title: "Quizzes",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/u/quizzes",
        showInSidebar: true,
        element: <UserQuizView />,
      },
      {
        title: "Chess Puzzles",
        icon: <Puzzle className="h-5 w-5" />,
        path: "/u/chess-puzzles",
        showInSidebar: isChessPuzzleEnabled ? true : false,
        element: <ChessPuzzlesPage />,
      },
      {
        title: "Maths Wallets",
        icon: <Wallet className="h-5 w-5" />,
        path: "/u/maths-wallets",
        showInSidebar: isMathsWalletsEnabled ? true : false,
        element: <MathsWalletsPage />,
      },
      {
        title: "Maths Wiki Page",
        icon: <Wallet className="h-5 w-5" />,
        path: "/u/maths-wallets/wiki/:slug",
        showInSidebar: false,
        element: <MathsWikiPage />,
      },
      {
        title: "Maths Wallet",
        icon: <Wallet className="h-5 w-5" />,
        path: "/u/maths-wallets/w/:slug",
        showInSidebar: false,
        element: <MathsWalletPlayPage />,
      },
      {
        title: "Hub Wallet",
        icon: <Wallet className="h-5 w-5" />,
        path: "/u/maths-wallets/hub",
        showInSidebar: false,
        element: <HubWalletPage />,
      },
      {
        title: "Seed Wallet",
        icon: <Wallet className="h-5 w-5" />,
        path: "/u/maths-wallets/seed",
        showInSidebar: false,
        element: <SeedWalletPage />,
      },
      {
        title: "Lattice Wallet",
        icon: <Wallet className="h-5 w-5" />,
        path: "/u/maths-wallets/lattice",
        showInSidebar: false,
        element: <LatticeWalletPage />,
      },
      {
        title: "Hash Wallet",
        icon: <Wallet className="h-5 w-5" />,
        path: "/u/maths-wallets/hash",
        showInSidebar: false,
        element: <HashWalletPage />,
      },
      {
        title: "Rewards",
        icon: <Gift className="h-5 w-5" />,
        path: "/u/rewards",
        showInSidebar: true,
        element: <UserSatsRewardsPage />,
      },
      {
        title: "Quiz Attempt",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/u/quizzes/:quizID/attempt",
        showInSidebar: false,
        element: <UserQuizAttempt />,
      },
      {
        title: "Quiz Results",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/u/quizzes/:quizID/results",
        showInSidebar: false,
        element: <UserQuizResultPage />,
      },
      {
        title: "Settings",
        icon: <Settings className="h-4 w-4" />,
        path: "/u/settings",
        showInSidebar: true,
        element: <SettingsPage />,
      },
      {
        title: "Certificate Quizzes",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/u/quizzes/cert/:certID",
        showInSidebar: false,
        element: <UserCategoryCertificateQuizzes />,
      },

      // Page Not Found - Wildcard Route
      {
        title: "Page Not Found",
        icon: <XCircle className="h-4 w-4" />,
        path: "/*",
        showInSidebar: false,
        element: <PageNotFound />,
      },
    ],
  };
  return (
    <Fragment>
      <DashboardLayout routes={routes}>
        <Routes>{renderRoutes(routes.pages)}</Routes>
      </DashboardLayout>
    </Fragment>
  );
};
