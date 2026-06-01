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
        <h1 className="mt-4 text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">A quiet place for software notes worth keeping.</h1>

        <div className="prose-article mt-8 sm:mt-10">
          <p>
            Tech Notes is a space for short essays, technical notes, and observations from software work.
          </p>
          <p>
            The purpose is to keep useful ideas in one place: design decisions, implementation notes, tradeoffs, debugging records, and lessons that
            may be useful again later.
          </p>
          <h2>What belongs here</h2>
          <p>
            Practical guides, design notes, architecture thoughts, code-level details, and small findings from building or maintaining software.
          </p>
          <h2>Purpose</h2>
          <p>
            The goal is to make technical thinking easier to revisit, share, and build on over time.
          </p>
        </div>
      </div>
    </SiteShell>
  );
}
