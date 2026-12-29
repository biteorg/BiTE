import React from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { App as CapApp } from "@capacitor/app";
import { isNativeApp, walletPathForAppId } from "../../../utils/walletApp";

/**
 * Inside an installed Maths Wallet app, landing on the home page or the
 * dashboard goes to the app's own wallet instead. The website and the main
 * BiTE app (another app ID) are untouched.
 */
export const NativeWalletAppStart: React.FC = () => {
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const [home, setHome] = React.useState<string | null>(null);

  React.useEffect(() => {
    if (!isNativeApp()) return;
    CapApp.getInfo()
      .then((info) => setHome(walletPathForAppId(info.id)))
      .catch(() => undefined);
  }, []);

  React.useEffect(() => {
    if (home && (pathname === "/" || pathname === "/u/dashboard")) navigate(home, { replace: true });
  }, [home, pathname, navigate]);

  return null;
};
