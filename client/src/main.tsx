import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { OnHoldPage } from "./components/pages/common/OnHoldPage";
import "./index.css";

// BitcoinHighSchool.com is on hold (January 2027): every address shows the
// hold page and the app makes no calls to the server. To bring the site back,
// revert the pull request that made this change (it renders
// <Providers><App /></Providers> from "./providers" and "./App" again).
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <OnHoldPage />
  </StrictMode>
);
