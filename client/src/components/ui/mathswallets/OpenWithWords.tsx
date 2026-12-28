import React from "react";
import { AlertTriangle, Sprout } from "lucide-react";
import { newSeedWords, normaliseWords, wordsAreValid } from "../../../utils/seedKey";
import { buttonClass, inputClass } from "../../../utils/ledgerWallet";
import { Card } from "./LedgerWalletParts";

/** Make new 12 words (with a write-them-down step) or type existing ones. */
export const OpenWithWords: React.FC<{ onOpen: (words: string) => void; title?: string }> = ({ onOpen, title = "Open a Seed wallet" }) => {
  const [mode, setMode] = React.useState<"choose" | "new" | "restore">("choose");
  const [words, setWords] = React.useState("");
  const [wroteThemDown, setWroteThemDown] = React.useState(false);
  const [typed, setTyped] = React.useState("");
  const typedValid = wordsAreValid(typed);

  return (
    <Card title={title}>
      <p className="text-sm text-(--card-foreground) flex items-start gap-2">
        <AlertTriangle className="h-4 w-4 shrink-0 text-(--error) mt-0.5" />
        Never type the words of a real Bitcoin wallet here. These words are for Maths Wallets only.
      </p>

      {mode === "choose" && (
        <div className="flex flex-wrap gap-2">
          <button
            type="button"
            className={buttonClass}
            onClick={() => {
              setWords(newSeedWords());
              setMode("new");
            }}
          >
            <Sprout className="h-4 w-4" /> Make new words
          </button>
          <button type="button" className={buttonClass} onClick={() => setMode("restore")}>
            I have my 12 words
          </button>
        </div>
      )}

      {mode === "new" && (
        <>
          <p className="text-sm text-(--card-foreground)">
            Write these 12 words down, in order, on paper. They are the wallet: anyone with them can open it and spend
            its sats, on any device.
          </p>
          <ol className="grid grid-cols-3 gap-2 text-sm font-mono">
            {words.split(" ").map((w, i) => (
              <li key={i} className="rounded border border-(--border) px-2 py-1">
                <span className="text-(--muted-foreground)">{i + 1}.</span> {w}
              </li>
            ))}
          </ol>
          <label className="flex items-center gap-2 text-sm">
            <input type="checkbox" checked={wroteThemDown} onChange={(e) => setWroteThemDown(e.target.checked)} />I wrote
            them down
          </label>
          <button type="button" className={buttonClass + " self-start"} disabled={!wroteThemDown} onClick={() => onOpen(words)}>
            Open my wallet
          </button>
        </>
      )}

      {mode === "restore" && (
        <form
          className="flex flex-col gap-2"
          onSubmit={(e) => {
            e.preventDefault();
            if (typedValid) onOpen(typed);
          }}
        >
          <textarea
            className={inputClass}
            rows={3}
            value={typed}
            onChange={(e) => setTyped(e.target.value)}
            placeholder="word1 word2 … word12"
            autoCapitalize="none"
            autoComplete="off"
            spellCheck={false}
          />
          {typed && !typedValid && (
            <p className="text-sm text-(--muted-foreground)">
              {normaliseWords(typed).split(" ").length} of 12 words. Check the spelling and order: the last word is a
              checksum, so a mistake shows up here.
            </p>
          )}
          <button type="submit" className={buttonClass + " self-start"} disabled={!typedValid}>
            Open wallet
          </button>
        </form>
      )}
    </Card>
  );
};
