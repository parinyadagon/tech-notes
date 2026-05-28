import { Children, isValidElement, type ReactNode } from "react";
import { CopyCodeButton } from "./copy-code-button";

function extractText(node: ReactNode): string {
  if (typeof node === "string" || typeof node === "number") return String(node);
  if (Array.isArray(node)) return node.map(extractText).join("");
  if (isValidElement<{ children?: ReactNode }>(node)) return extractText(node.props.children);
  return "";
}

function getLanguage(children: ReactNode): string {
  const first = Children.toArray(children)[0];
  if (!isValidElement<{ className?: string }>(first)) return "text";
  const match = /language-([\w-]+)/.exec(first.props.className ?? "");
  return match?.[1] ?? "text";
}

export function CodeBlock({ children }: { children: ReactNode }) {
  const code = extractText(children).replace(/\n$/, "");
  const lang = getLanguage(children);

  return (
    <div className="code-block group relative my-6">
      <div className="flex items-center justify-between rounded-t-lg border border-b-0 border-border bg-muted/40 px-3 py-1.5">
        <span className="font-mono text-[11px] uppercase tracking-wider text-muted-foreground">{lang}</span>
        <CopyCodeButton code={code} />
      </div>
      <pre className="code-block-pre">{children}</pre>
    </div>
  );
}
