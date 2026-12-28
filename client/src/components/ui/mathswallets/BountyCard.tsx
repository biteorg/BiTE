import React from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Trophy } from "lucide-react";
import { mathsWalletAPI } from "../../../api/mathsWallet";
import { buttonClass, inputClass, short } from "../../../utils/ledgerWallet";
import { Card, CopyButton } from "./LedgerWalletParts";

type TBounty = {
  kind: string;
  publicKey: string;
  amountSats: number;
  createdAt: string;
  claimedAt: string | null;
  claimed: boolean;
  messageToSign: string;
};

const SIGNATURE: Record<string, string> = {
  HUB: "a BIP-340 Schnorr signature (secp256k1)",
  SEED: "a BIP-340 Schnorr signature (secp256k1)",
  LATTICE: "an ML-DSA-44 signature (FIPS 204, empty context)",
  HASH: "an SLH-DSA-SHA2-128s signature (FIPS 205, empty context)",
};

/** The standing prize for cracking this kind of wallet. */
export const BountyCard: React.FC<{ kind: "HUB" | "SEED" | "LATTICE" | "HASH" }> = ({ kind }) => {
  const queryClient = useQueryClient();
  const [open, setOpen] = React.useState(false);
  const [signature, setSignature] = React.useState("");
  const { data } = useQuery({ queryKey: ["mathswallet-bounties"], queryFn: () => mathsWalletAPI.getBounties() });
  const bounty: TBounty | undefined = (data?.data as TBounty[] | undefined)?.find((b) => b.kind === kind);

  const claim = useMutation({
    mutationFn: () => mathsWalletAPI.claimBounty(kind, signature.trim()),
    onSuccess: () => queryClient.invalidateQueries(),
  });

  if (!bounty) return null;
  const since = new Date(bounty.createdAt).toLocaleDateString();

  return (
    <Card title="Bounty">
      <p className="flex items-center gap-2 text-(--card-foreground)">
        <Trophy className="h-5 w-5 text-(--primary)" />
        {bounty.claimed ? (
          <span>
            Cracked on {new Date(bounty.claimedAt!).toLocaleDateString()}. The {bounty.amountSats}-sat bounty has been
            paid.
          </span>
        ) : (
          <span>
            <strong>{bounty.amountSats} sats</strong> to whoever cracks this wallet&apos;s maths. Uncracked since {since}.
          </span>
        )}
      </p>
      {!bounty.claimed && (
        <>
          <button type="button" className="self-start text-sm text-(--primary) hover:underline" onClick={() => setOpen(!open)}>
            {open ? "Hide the challenge" : "See the challenge"}
          </button>
          {open && (
            <div className="flex flex-col gap-2 text-sm">
              <p className="text-(--muted-foreground)">
                BitcoinHighSchool.com made this key and threw the private key away at once. Nobody knows it. To win,
                find the private key from the public key alone, then sign the message below with {SIGNATURE[kind]}.
              </p>
              <div className="flex flex-wrap items-center gap-2">
                <span>Public key:</span>
                <span className="font-mono">{short(bounty.publicKey)}</span>
                <CopyButton text={bounty.publicKey} label="Copy" />
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <span>Message to sign (32-byte hash, yours alone):</span>
                <span className="font-mono">{short(bounty.messageToSign)}</span>
                <CopyButton text={bounty.messageToSign} label="Copy" />
              </div>
              <textarea
                className={inputClass + " font-mono"}
                rows={3}
                value={signature}
                onChange={(e) => setSignature(e.target.value)}
                placeholder="Paste your signature (hex)"
                spellCheck={false}
              />
              <button
                type="button"
                className={buttonClass + " self-start"}
                disabled={!signature.trim() || claim.isPending}
                onClick={() => claim.mutate()}
              >
                Claim the bounty
              </button>
              {claim.isSuccess && <p className="text-(--primary)">You cracked it! The bounty is in your Hub wallet.</p>}
              {claim.isError && <p className="text-(--error)">{claim.error.message}</p>}
            </div>
          )}
        </>
      )}
    </Card>
  );
};
