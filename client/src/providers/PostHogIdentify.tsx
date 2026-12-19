import { useEffect, useRef } from "react";
import { usePostHog } from "@posthog/react";
import { useAuthStore } from "../stores/auth";

/**
 * Tells PostHog which signed-in BiTE user this browser belongs to, so that
 * feature flags (e.g. "maths-wallets") can be released to one account first
 * and analytics can be split per user. Clears the identity on sign-out.
 */
export const PostHogIdentify: React.FC = () => {
  const posthog = usePostHog();
  const user = useAuthStore((state) => state.auth.user);
  const identifiedID = useRef<string>("");

  useEffect(() => {
    if (!posthog) return;

    if (user?.id) {
      if (identifiedID.current === user.id) return;
      posthog.identify(user.id, {
        email: user.email,
        role: user.role,
      });
      identifiedID.current = user.id;
      posthog.reloadFeatureFlags();
      return;
    }

    if (identifiedID.current) {
      posthog.reset();
      identifiedID.current = "";
    }
  }, [posthog, user?.id, user?.email, user?.role]);

  return null;
};
