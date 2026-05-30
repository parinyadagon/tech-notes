"use client";

import { useEffect } from "react";
import Link from "next/link";
import { SiteShell } from "@/components/site-shell";

export default function ErrorPage({ error, unstable_retry }: { error: Error & { digest?: string }; unstable_retry: () => void }) {
  useEffect(() => {
    console.error(error);
  }, [error]);

  return (
    <SiteShell>
      <div className="mx-auto max-w-3xl px-4 sm:px-6 pt-12 pb-14 sm:pt-16 sm:pb-16 lg:pt-20">
        <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">500</p>
        <h1 className="mt-4 text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">Something went wrong.</h1>
        <p className="mt-4 text-muted-foreground">An unexpected error occurred. Please try again or return home.</p>
        <div className="mt-8 flex items-center gap-4">
          <button
            onClick={unstable_retry}
            className="font-mono text-xs uppercase tracking-widest text-foreground underline underline-offset-4 hover:text-muted-foreground transition-colors">
            Try again
          </button>
          <Link href="/" className="font-mono text-xs uppercase tracking-widest text-muted-foreground hover:text-foreground transition-colors">
            Go home
          </Link>
        </div>
      </div>
    </SiteShell>
  );
}
