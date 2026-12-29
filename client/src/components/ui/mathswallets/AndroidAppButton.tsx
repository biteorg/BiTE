import React from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Download } from "lucide-react";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import { isAndroidBrowser, isNativeApp } from "../../../utils/walletApp";

type Props = { app: string; title: string };

/**
 * "Get the Android app" for one wallet. Optional: the wallet works the same
 * here and earns the same sats. Hidden inside an app, and until the APKs are
 * published. Each download is counted for the admin.
 */
export const AndroidAppButton: React.FC<Props> = ({ app, title }) => {
  const native = isNativeApp();
  const { data } = useQuery({
    queryKey: ["mathswallet-apps"],
    queryFn: () => mathsWalletAPI.getWalletApps(),
    enabled: !native,
    staleTime: 10 * 60 * 1000,
  });
  const download = useMutation({
    mutationFn: () => mathsWalletAPI.downloadWalletApp(app),
    onSuccess: (res: { data: { url: string } }) => {
      window.location.href = res.data.url;
    },
  });

  if (native || !data?.data?.enabled) return null;

  if (!isAndroidBrowser()) {
    return (
      <p className="text-xs text-(--muted-foreground)">
        Also available as an Android app: open this page on an Android phone to download it. Optional: this wallet
        works the same here.
      </p>
    );
  }

  return (
    <div className="flex flex-wrap items-center gap-2">
      <button
        type="button"
        className="inline-flex items-center gap-1 rounded-md border border-(--primary) px-3 py-1.5 text-sm text-(--primary) hover:bg-(--primary)/10 disabled:opacity-60"
        disabled={download.isPending}
        onClick={() => download.mutate()}
      >
        <Download className="h-4 w-4" /> {download.isPending ? "Starting download…" : `Get the ${title} Android app`}
      </button>
      <span className="text-xs text-(--muted-foreground)">Optional: this wallet works the same here.</span>
      {download.isError && (
        <span className="w-full text-xs text-red-600">{(download.error as Error).message}</span>
      )}
    </div>
  );
};
