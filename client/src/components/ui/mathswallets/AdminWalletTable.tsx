import React from "react";
import { Link } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import { useNotificationStore } from "../../../stores/notification";
import { PAYOUT_STATUS_TEXT, type TMathsWallet } from "../../../types/mathsWallet";

export const AdminWalletTable: React.FC = () => {
  const queryClient = useQueryClient();
  const showCardNotification = useNotificationStore((s) => s.showCardNotification);
  const hideCardNotification = useNotificationStore((s) => s.hideCardNotification);
  const { data, isPending, isError, error } = useQuery({
    queryKey: ["mathswallet-admin-wallets"],
    queryFn: () => mathsWalletAPI.adminGetWallets(),
  });

  const setStatus = useMutation({
    mutationFn: mathsWalletAPI.adminSetWalletStatus,
    onSuccess: (res: { message: string }) => {
      showCardNotification({ type: "success", message: res.message });
      setTimeout(() => hideCardNotification(), 3000);
      queryClient.invalidateQueries({ queryKey: ["mathswallet-admin-wallets"] });
    },
    onError: (e: Error) => {
      showCardNotification({ type: "error", message: e.message });
      setTimeout(() => hideCardNotification(), 6000);
    },
  });

  const wallets: TMathsWallet[] = data?.data ?? [];
  const cap: number | undefined = data?.meta?.maxPayoutSats;

  return (
    <div className="mb-10">
      <div className="flex flex-wrap items-center justify-between gap-3 mb-3">
        <div>
          <h2 className="text-xl font-semibold text-(--foreground)">Wallets</h2>
          {cap !== undefined && (
            <p className="text-sm text-(--muted-foreground)">Prize cap per crack: {cap} sats</p>
          )}
        </div>
        <Link
          to="/a/maths-wallets/wallet/new"
          className="inline-flex items-center gap-2 rounded-md bg-(--primary) px-4 py-2
           text-sm font-medium text-(--primary-foreground) hover:bg-(--primary-hover)"
        >
          <Plus className="h-4 w-4" /> New wallet
        </Link>
      </div>

      {isPending && <p className="text-(--muted-foreground)">Loading…</p>}
      {isError && <p className="text-(--error)">{(error as Error).message}</p>}
      {!isPending && !isError && wallets.length === 0 && (
        <p className="text-(--muted-foreground)">No wallets yet.</p>
      )}

      {wallets.length > 0 && (
        <div className="overflow-x-auto rounded-(--radius) border border-(--border)">
          <table className="min-w-full text-sm">
            <thead className="bg-(--muted) text-left">
              <tr>
                <th className="px-3 py-2">Wallet</th>
                <th className="px-3 py-2">Clue</th>
                <th className="px-3 py-2">Balance</th>
                <th className="px-3 py-2">Status</th>
                <th className="px-3 py-2">Prize</th>
                <th className="px-3 py-2"></th>
              </tr>
            </thead>
            <tbody>
              {wallets.map((w) => (
                <tr key={w.slug} className="border-t border-(--border) align-top">
                  <td className="px-3 py-2">
                    <Link to={`/a/maths-wallets/wallet/${w.slug}`} className="text-(--primary) hover:underline">
                      {w.title}
                    </Link>
                    <div className="font-mono text-xs text-(--muted-foreground)">{w.slug}</div>
                  </td>
                  <td className="px-3 py-2 font-mono text-xs max-w-[14rem] break-all">{w.clue}</td>
                  <td className="px-3 py-2">{w.balanceSats}</td>
                  <td className="px-3 py-2">
                    {w.status}
                    {w.crackedByUserID && (
                      <div className="text-xs text-(--muted-foreground)">by {w.crackedByUserID.slice(0, 8)}…</div>
                    )}
                  </td>
                  <td className="px-3 py-2">
                    {w.latestPayout ? (
                      <>
                        {w.latestPayout.amountSats} sats · {PAYOUT_STATUS_TEXT[w.latestPayout.status]}
                        {w.latestPayout.info && (
                          <div className="text-xs text-(--muted-foreground) max-w-[16rem]">{w.latestPayout.info}</div>
                        )}
                      </>
                    ) : (
                      "—"
                    )}
                  </td>
                  <td className="px-3 py-2 whitespace-nowrap">
                    {w.status !== "CRACKED" && (
                      <button
                        type="button"
                        className="rounded-md border border-(--border) px-3 py-1 text-xs hover:bg-(--muted)"
                        disabled={setStatus.isPending}
                        onClick={() =>
                          setStatus.mutate({ slug: w.slug, status: w.status === "ACTIVE" ? "PAUSED" : "ACTIVE" })
                        }
                      >
                        {w.status === "ACTIVE" ? "Pause" : "Open"}
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
};
