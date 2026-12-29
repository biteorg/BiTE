import React from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import { useNotificationStore } from "../../../stores/notification";
import { SCHEME_NAMES, type TMathsWalletScheme } from "../../../types/mathsWallet";

type TPuzzleTypeRow = {
  slug: string;
  title: string;
  level: number;
  scheme: TMathsWalletScheme;
  status: string;
  players: number;
  cracked: number;
  giftsGiven: number;
  giftsLeft: number;
  balanceSats: number;
  appPeople: number;
  appDownloads: number;
};
type TKindRow = {
  kind: string;
  people: number;
  accounts: number;
  balanceSats: number;
  appPeople: number;
  appDownloads: number;
};
type TStats = {
  puzzleTypes: TPuzzleTypeRow[];
  lightning: TKindRow[];
  levels: { level: number; types: number; openedAll: number }[];
  allTypes: number;
  openedEverything: number;
  appsEnabled: boolean;
  note: string;
};

const Downloads: React.FC<{ people: number; downloads: number }> = ({ people, downloads }) => (
  <>
    {people}
    {downloads > people && <span className="block text-xs text-(--muted-foreground)">{downloads} downloads</span>}
  </>
);

const KIND_NAMES: Record<string, string> = { HUB: "Hub wallet", SEED: "Seed wallet", LATTICE: "Lattice wallet", HASH: "Hash wallet" };
const KIND_LEVEL: Record<string, number> = { HUB: 3, SEED: 3, LATTICE: 4, HASH: 4 };

const th = "px-3 py-2 font-medium";
const td = "px-3 py-2";

/** Admin view of the wallets: who uses them, and Open / Pause for puzzle types. */
export const AdminWalletTable: React.FC = () => {
  const queryClient = useQueryClient();
  const showCardNotification = useNotificationStore((s) => s.showCardNotification);
  const hideCardNotification = useNotificationStore((s) => s.hideCardNotification);
  const { data, isPending, isError, error } = useQuery({
    queryKey: ["mathswallet-admin-stats"],
    queryFn: () => mathsWalletAPI.adminGetStats(),
  });

  const setStatus = useMutation({
    mutationFn: mathsWalletAPI.adminSetWalletStatus,
    onSuccess: (res: { message: string }) => {
      showCardNotification({ type: "success", message: res.message });
      setTimeout(() => hideCardNotification(), 3000);
      queryClient.invalidateQueries({ queryKey: ["mathswallet-admin-stats"] });
    },
    onError: (e: Error) => {
      showCardNotification({ type: "error", message: e.message });
      setTimeout(() => hideCardNotification(), 6000);
    },
  });

  const stats: TStats | undefined = data?.data;

  return (
    <div className="mb-10 flex flex-col gap-6">
      <div>
        <h2 className="text-xl font-semibold text-(--foreground)">Wallets</h2>
        <p className="text-sm text-(--muted-foreground)">
          Every player gets their own copy of each puzzle wallet, with a puzzle made for them. You only open or pause
          a wallet type.
        </p>
      </div>
      {isPending && <p className="text-(--muted-foreground)">Loading…</p>}
      {isError && <p className="text-(--error)">{(error as Error).message}</p>}

      {stats && (
        <>
          <div className="rounded-(--radius) border border-(--border) bg-(--card) p-4">
            <p className="text-sm text-(--muted-foreground)">People who have opened every wallet type</p>
            <p className="text-3xl font-bold text-(--foreground)">
              {stats.openedEverything}{" "}
              <span className="text-base font-normal text-(--muted-foreground)">of all {stats.allTypes} open types</span>
            </p>
            <div className="mt-3 grid grid-cols-2 sm:grid-cols-4 gap-3">
              {stats.levels.map((l) => (
                <div key={l.level} className="rounded-md border border-(--border) p-3">
                  <p className="text-xs uppercase tracking-wide text-(--muted-foreground)">Level {l.level}</p>
                  <p className="text-xl font-semibold text-(--foreground)">{l.openedAll}</p>
                  <p className="text-xs text-(--muted-foreground)">
                    opened all {l.types} {l.types === 1 ? "type" : "types"}
                  </p>
                </div>
              ))}
            </div>
            <p className="mt-2 text-xs text-(--muted-foreground)">
              Paused types aren&apos;t counted. {stats.note}
            </p>
          </div>

          <div className="overflow-x-auto rounded-(--radius) border border-(--border)">
            <table className="min-w-full text-sm">
              <thead className="bg-(--muted) text-left">
                <tr>
                  <th className={th}>Puzzle wallet</th>
                  <th className={th}>Level</th>
                  <th className={th}>Status</th>
                  <th className={th}>Players</th>
                  <th className={th}>Cracked</th>
                  <th className={th}>100-sat gifts left</th>
                  <th className={th}>Sats held</th>
                  <th className={th}>Android app</th>
                  <th className={th}></th>
                </tr>
              </thead>
              <tbody>
                {stats.puzzleTypes.map((w) => (
                  <tr key={w.slug} className="border-t border-(--border)">
                    <td className={td}>
                      <span className="font-medium">{w.title}</span>
                      <span className="block text-xs text-(--muted-foreground)">{SCHEME_NAMES[w.scheme] ?? w.scheme}</span>
                    </td>
                    <td className={td}>{w.level}</td>
                    <td className={td}>{w.status === "PAUSED" ? "Paused" : "Open"}</td>
                    <td className={td}>{w.players}</td>
                    <td className={td}>{w.cracked}</td>
                    <td className={td}>{w.giftsLeft} of 10</td>
                    <td className={td}>{w.balanceSats.toLocaleString()}</td>
                    <td className={td}>
                      <Downloads people={w.appPeople} downloads={w.appDownloads} />
                    </td>
                    <td className={td + " whitespace-nowrap"}>
                      <button
                        type="button"
                        className="rounded-md border border-(--border) px-3 py-1 text-xs hover:bg-(--muted)"
                        disabled={setStatus.isPending}
                        onClick={() =>
                          setStatus.mutate({ slug: w.slug, status: w.status === "PAUSED" ? "ACTIVE" : "PAUSED" })
                        }
                      >
                        {w.status === "PAUSED" ? "Open" : "Pause"}
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <div className="overflow-x-auto rounded-(--radius) border border-(--border)">
            <table className="min-w-full text-sm">
              <thead className="bg-(--muted) text-left">
                <tr>
                  <th className={th}>Lightning wallet</th>
                  <th className={th}>Level</th>
                  <th className={th}>People who opened it</th>
                  <th className={th}>Wallets</th>
                  <th className={th}>Sats held</th>
                  <th className={th}>Android app</th>
                </tr>
              </thead>
              <tbody>
                {stats.lightning.map((k) => (
                  <tr key={k.kind} className="border-t border-(--border)">
                    <td className={td + " font-medium"}>{KIND_NAMES[k.kind] ?? k.kind}</td>
                    <td className={td}>{KIND_LEVEL[k.kind]}</td>
                    <td className={td}>{k.people}</td>
                    <td className={td}>{k.accounts}</td>
                    <td className={td}>{k.balanceSats.toLocaleString()}</td>
                    <td className={td}>
                      <Downloads people={k.appPeople} downloads={k.appDownloads} />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <p className="text-xs text-(--muted-foreground) -mt-3">
            Seed and Level 4 wallets belong to their 12 words, so one set of words shared by several people is one
            wallet.
          </p>
          <p className="text-xs text-(--muted-foreground) -mt-3">
            Android app: people who downloaded it (and total downloads, if some downloaded more than once).{" "}
            {stats.appsEnabled ? "Downloads are on." : "Download buttons are hidden until the APKs are published."}
          </p>
        </>
      )}
    </div>
  );
};
