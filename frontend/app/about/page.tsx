import type { Metadata } from "next";
import { SiteShell } from "@/components/site-shell";

export const metadata: Metadata = {
  title: "About Tech Notes",
  description: "About the writing space behind Tech Notes.",
  alternates: { canonical: "/about" },
  openGraph: {
    title: "About Tech Notes",
    description: "About the writing space behind Tech Notes.",
    url: "/about",
    images: [{ url: "/opengraph-image", width: 1200, height: 630, alt: "About Tech Notes" }],
  },
  twitter: {
    card: "summary_large_image",
    title: "About Tech Notes",
    description: "About the writing space behind Tech Notes.",
    images: ["/opengraph-image"],
  },
};

export default function AboutPage() {
  return (
    <SiteShell>
      <div className="mx-auto max-w-3xl px-4 sm:px-6 pt-12 sm:pt-16 lg:pt-20">
        <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">About Tech Notes</p>
        <h1 className="mt-4 text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">A quiet place for notes that are worth keeping.</h1>

        <div className="prose-article mt-8 sm:mt-10">
          <p>
            Tech Notes is a place for short essays, technical notes, and reflections from software work. It is less about presenting finished projects
            and more about recording the thinking, tradeoffs, and lessons behind them.
          </p>
          <p>
            Some posts are practical guides. Some are design notes. Some are small observations from debugging, shipping, or revisiting an idea after
            it has had time to settle.
          </p>
          <h2>What belongs here</h2>
          <p>
            Anything that helps explain a decision, remember a lesson, or make a technical idea easier to reuse later. The goal is clarity, not a
            polished case study.
          </p>
          <h2>Why keep notes public</h2>
          <p>
            Writing in public keeps the ideas honest. If a note is useful to someone else, even better. If not, it still becomes a record of how a
            problem was understood at the time.
          </p>
          <h2>Elsewhere</h2>
          <p>For finished work and broader background, use the main portfolio. This space stays focused on the notes.</p>
        </div>
      </div>
    </SiteShell>
  );
}
