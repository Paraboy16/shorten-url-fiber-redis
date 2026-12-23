import { useEffect, useState } from "react";

export function CopyButton({ text }: { text: string }) {
  const [state, setState] = useState<"idle" | "copied" | "failed">("idle");

  useEffect(() => {
    if (state === "idle") return;
    const timer = setTimeout(() => setState("idle"), 2000);
    return () => clearTimeout(timer);
  }, [state]);

  async function copy() {
    try {
      // Undefined when the page isn't served over HTTPS or localhost.
      await navigator.clipboard.writeText(text);
      setState("copied");
    } catch {
      setState("failed");
    }
  }

  return (
    <button type="button" className="copy" onClick={copy} aria-label={`Copy ${text}`}>
      <span aria-live="polite">{state === "copied" ? "Copied" : state === "failed" ? "Can't copy" : "Copy"}</span>
    </button>
  );
}
