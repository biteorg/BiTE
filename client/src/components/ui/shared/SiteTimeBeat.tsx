import React, { useEffect, useRef } from "react";
import { useLocation } from "react-router-dom";
import { SERVER_URL } from "../../../constants/urls";

const BEAT_MS = 30_000;
const VISITOR_KEY = "bite-visitor-id";

let memoryVisitorId = "";

const newId = (): string => {
  try {
    if (typeof crypto !== "undefined" && "randomUUID" in crypto) return crypto.randomUUID();
  } catch {
    /* fall through */
  }
  return "xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx".replace(/[xy]/g, (c) => {
    const r = (Math.random() * 16) | 0;
    return (c === "x" ? r : (r & 0x3) | 0x8).toString(16);
  });
};

/** A random ID for this browser, kept in localStorage when allowed. */
const getVisitorId = (): string => {
  try {
    const saved = localStorage.getItem(VISITOR_KEY);
    if (saved) return saved;
    const id = newId();
    localStorage.setItem(VISITOR_KEY, id);
    return id;
  } catch {
    if (!memoryVisitorId) memoryVisitorId = newId();
    return memoryVisitorId;
  }
};

/**
 * Every 30 seconds, if this tab is visible, tells the server one more
 * 30-second slice of time was spent on the current page. Hidden tabs and
 * closed laptops send nothing. Failures are ignored.
 */
export const SiteTimeBeat: React.FC = () => {
  const location = useLocation();
  const pathRef = useRef(location.pathname);
  pathRef.current = location.pathname;

  useEffect(() => {
    const timer = window.setInterval(() => {
      if (document.visibilityState !== "visible") return;
      fetch(`${SERVER_URL}/sitetime/beat`, {
        method: "POST",
        body: JSON.stringify({ visitorId: getVisitorId(), path: pathRef.current }),
        headers: { "Content-type": "application/json" },
        keepalive: true,
      }).catch(() => undefined);
    }, BEAT_MS);
    return () => window.clearInterval(timer);
  }, []);

  return null;
};
