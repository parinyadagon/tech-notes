import type { Metadata } from "next";
import { SiteShell } from "@/components/site-shell";

export const metadata: Metadata = {
  title: "About",
  description: "About the author behind Tech Notes.",
  alternates: { canonical: "/about" },
  openGraph: {
    title: "About — Tech Notes",
    description: "About the author behind Tech Notes.",
    url: "/about",
    images: [{ url: "/opengraph-image", width: 1200, height: 630, alt: "About — Tech Notes" }],
  },
  twitter: {
    card: "summary_large_image",
    title: "About — Tech Notes",
    description: "About the author behind Tech Notes.",
    images: ["/opengraph-image"],
  },
};

export default function AboutPage() {
  return (
    <SiteShell>
      <div className="mx-auto max-w-3xl px-4 sm:px-6 pt-12 sm:pt-16 lg:pt-20">
        <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">About</p>
        <h1 className="mt-4 text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">A few notes on the author.</h1>

        <div className="prose-article mt-8 sm:mt-10">
          <p>
            I&apos;m a software engineer interested in the seams between systems — where databases meet caches, where models meet UI, where good ideas
            meet production constraints.
          </p>
          <p>
            I write here because writing forces clarity. If a thought can&apos;t survive being put into sentences, it probably wasn&apos;t a thought
            yet.
          </p>
          <h2>What I work on</h2>
          <p>
            Mostly distributed systems, developer tooling, and applied AI. I have a soft spot for boring technology that quietly outperforms the new
            hotness.
          </p>
          <h2>Get in touch</h2>
          <p>The fastest way to reach me is via GitHub or LinkedIn — links in the footer.</p>
        </div>
      </div>
    </SiteShell>
  );
}
