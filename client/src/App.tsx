import React, { Fragment } from "react";
import { BrowserRouter, Navigate, Route, Routes, useLocation } from "react-router-dom";
import "./App.css";
import { NotificationInitializer } from "./components/ui/shared/NotificationInitializer";
import { useAuthStore } from "./stores/auth";
import { AuthRoutes } from "./routes/authRoutes";
import { UserRoutes } from "./routes/userRoutes";
import { AdminRoutes } from "./routes/adminRoutes";
import { useGlobalRequestInterceptor } from "./hooks/use-global-request-interceptor";
import { useAndroidBackButton } from "./hooks/useAndroidBackButton";
import { PageCapturer } from "./components/ui/shared/PageCapturer";
import { SiteTimeBeat } from "./components/ui/shared/SiteTimeBeat";
import { LandingPage } from "./components/pages/common/LandingPage";
import { InitSignInWithRefreshToken } from "./components/pages/auth/InitSignInWithRefreshToken";
import { PrivacyPolicy } from "./components/pages/common/PrivacyPolicy";
import { TermsOfService } from "./components/pages/common/TermsOfService";
import { Contact } from "./components/pages/common/Contact";
import { RewardsInfoPage } from "./components/pages/common/rewards/RewardsInfoPage";
import { WalletAppRoutes } from "./routes/walletAppRoutes";
import { NativeWalletAppStart } from "./components/ui/shared/NativeWalletAppStart";

/** Signed out inside a wallet app: sign in, then come back to the wallet. */
const AppSignIn: React.FC = () => {
  const { pathname } = useLocation();
  return <Navigate to={`/auth/signin?next=${encodeURIComponent(pathname)}`} replace />;
};

export const App: React.FC = () => {
  const auth = useAuthStore((state) => state.auth);
  const isLoggedIn = !!auth.accessToken;
  const isLoggedInUser = isLoggedIn && auth.user.role === "USER";
  const isLoggedInAdmin = isLoggedIn && auth.user.role === "ADMIN";

  useGlobalRequestInterceptor();
  useAndroidBackButton();

  return (
    <div className="bg-(--clr-background)  min-h-screen overflow-x-hidden">
      <BrowserRouter>
        <NotificationInitializer />
        <PageCapturer />
        <SiteTimeBeat />
        <InitSignInWithRefreshToken />
        <NativeWalletAppStart />
        {!isLoggedIn && (
          <Fragment>
            <Routes>
              <Route path="/" element={<LandingPage />} />
              <Route path="/rewards" element={<RewardsInfoPage />} />
              <Route path="/privacy-policy" element={<PrivacyPolicy />} />
              <Route path="/terms-of-service" element={<TermsOfService />} />
              <Route path="/contact" element={<Contact />} />
              <Route path="/app/*" element={<AppSignIn />} />
              <Route path="/*" element={<AuthRoutes />} />
            </Routes>
          </Fragment>
        )}

        {isLoggedInUser && (
          <Fragment>
            <Routes>
              <Route path="/" element={<LandingPage />} />
              <Route path="/rewards" element={<RewardsInfoPage />} />
              <Route path="/app/*" element={<WalletAppRoutes />} />
              <Route path="/*" element={<UserRoutes />} />
              <Route
                path="/"
                element={<Navigate to="/u/dashboard" replace />}
              />
            </Routes>
          </Fragment>
        )}

        {isLoggedInAdmin && (
          <Fragment>
            <Routes>
              <Route path="/" element={<LandingPage />} />
              <Route path="/rewards" element={<RewardsInfoPage />} />
              <Route path="/*" element={<AdminRoutes />} />
              <Route
                path="/"
                element={<Navigate to="/a/dashboard" replace />}
              />
            </Routes>
          </Fragment>
        )}
      </BrowserRouter>
    </div>
  );
};
