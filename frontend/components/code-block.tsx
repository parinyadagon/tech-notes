"use client";

import { useEffect, useState } from "react";
import { Check, Copy } from "lucide-react";
import { createHighlighterCore } from "shiki/core";
import { createOnigurumaEngine } from "shiki/engine/oniguruma";
import { useTheme } from "./theme-provider";

const highlighterPromise = (async () => {
  const [ts, tsx, bash, json, css, html, go, sql, yaml, mdx] = await Promise.all([
    import("shiki/langs/typescript.mjs"),
    import("shiki/langs/tsx.mjs"),
    import("shiki/langs/bash.mjs"),
    import("shiki/langs/json.mjs"),
    import("shiki/langs/css.mjs"),
    import("shiki/langs/html.mjs"),
    import("shiki/langs/go.mjs"),
    import("shiki/langs/sql.mjs"),
    import("shiki/langs/yaml.mjs"),
    import("shiki/langs/mdx.mjs"),
  ]);
  const [dark, light] = await Promise.all([import("shiki/themes/github-dark-dimmed.mjs"), import("shiki/themes/github-light.mjs")]);
  return createHighlighterCore({
    themes: [dark.default, light.default],
    langs: [ts.default, tsx.default, bash.default, json.default, css.default, html.default, go.default, sql.default, yaml.default, mdx.default],
    engine: createOnigurumaEngine(() => import("shiki/wasm")),
  });
})();

async function codeToHtml(code: string, opts: { lang: string; theme: string }): Promise<string> {
  const hl = await highlighterPromise;
  const langs = hl.getLoadedLanguages();
  const lang = langs.includes(opts.lang) ? opts.lang : "text";
  return hl.codeToHtml(code, { lang, theme: opts.theme });
}

type Props = {
  code: string;
  lang?: string;
};

export function CodeBlock({ code, lang = "ts" }: Props) {
  const { theme } = useTheme();
  const [html, setHtml] = useState<string>("");
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    let active = true;
    codeToHtml(code, {
      lang,
      theme: theme === "dark" ? "github-dark-dimmed" : "github-light",
    })
      .then((out) => {
        if (active) setHtml(out);
      })
      .catch(() => {
        if (active) setHtml(`<pre><code>${escapeHtml(code)}</code></pre>`);
      });
    return () => {
      active = false;
    };
  }, [code, lang, theme]);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(code);
      setCopied(true);
      setTimeout(() => setCopied(false), 1600);
    } catch {
      // ignore
    }
  };

  return (
    <div className="group relative my-6">
      <div className="flex items-center justify-between rounded-t-lg border border-b-0 border-border bg-muted/40 px-3 py-1.5">
        <span className="font-mono text-[11px] uppercase tracking-wider text-muted-foreground">{lang}</span>
        <button
          onClick={handleCopy}
          aria-label="Copy code"
          className="inline-flex items-center gap-1.5 rounded-md px-2 py-1 text-[11px] text-muted-foreground transition-colors hover:bg-accent hover:text-foreground">
          {copied ? <Check size={12} /> : <Copy size={12} />}
          {copied ? "Copied" : "Copy"}
        </button>
      </div>
      <div
        className="shiki-host overflow-x-auto rounded-b-lg border border-border bg-[var(--color-code-bg)] [&_pre]:!my-0 [&_pre]:!rounded-none [&_pre]:!border-0 [&_pre]:!bg-transparent [&_pre]:p-4 [&_pre]:text-[0.85rem] [&_pre]:leading-relaxed"
        dangerouslySetInnerHTML={{ __html: html || `<pre><code>${escapeHtml(code)}</code></pre>` }}
      />
    </div>
  );
}

function escapeHtml(s: string) {
  return s.replace(/[&<>]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;" })[c]!);
}
