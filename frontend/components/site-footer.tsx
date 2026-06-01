import Link from "next/link";
import { ExternalLink } from "lucide-react";

export function SiteFooter() {
  return (
    <footer className="mt-24 border-t border-border">
      <div className="mx-auto grid max-w-3xl grid-cols-[minmax(0,1fr)_auto] items-start gap-4 px-4 py-8 text-xs text-muted-foreground sm:px-6">
        <p className="max-w-xs leading-relaxed">(c) {new Date().getFullYear()} - Notes by Parinya.</p>
        <nav aria-label="Footer navigation" className="flex min-w-0 flex-col items-end gap-2">
          <div className="flex max-w-32 flex-wrap items-center justify-end gap-x-4 gap-y-2 sm:max-w-none">
            <a
              href="https://github.com/parinyadagon"
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1.5 transition-colors hover:text-foreground">
              <ExternalLink size={12} /> GitHub
            </a>
            <a
              href="https://linkedin.com"
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1.5 transition-colors hover:text-foreground">
              <ExternalLink size={12} /> LinkedIn
            </a>
          </div>
          <Link href="/secure" className="font-mono uppercase tracking-wider transition-colors hover:text-foreground">
            Secure
          </Link>
        </nav>
      </div>
    </footer>
  );
}
