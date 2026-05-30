import type { Metadata } from "next";
import Link from "next/link";
import { SiteShell } from "@/components/site-shell";

export const metadata: Metadata = {
  title: "404 — Page Not Found",
  description: "The page you're looking for doesn't exist.",
  robots: { index: false, follow: false },
};

export default function NotFoundPage() {
  return (
    <SiteShell>
      <div className="mx-auto max-w-3xl px-4 sm:px-6 pt-12 pb-14 sm:pt-16 sm:pb-16 lg:pt-20">
        <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">404</p>
        <h1 className="mt-4 text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">Page not found.</h1>
        <p className="mt-4 text-muted-foreground">The page you&apos;re looking for doesn&apos;t exist or has been moved.</p>
        <div className="mt-8">
          <Link
            href="/"
            className="font-mono text-xs uppercase tracking-widest text-foreground underline underline-offset-4 hover:text-muted-foreground transition-colors">
            Go home
          </Link>
        </div>
      </div>
    </SiteShell>
  );
}
