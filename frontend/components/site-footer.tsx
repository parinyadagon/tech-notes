import { ExternalLink } from "lucide-react";

export function SiteFooter() {
  return (
    <footer className="mt-24 border-t border-border">
      <div className="mx-auto flex max-w-3xl flex-row items-center justify-between gap-3 px-4 sm:px-6 py-8 text-xs text-muted-foreground">
        <p>© {new Date().getFullYear()} — Built with intent.</p>
        <div className="flex items-center gap-4">
          <a
            href="https://github.com"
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
      </div>
    </footer>
  );
}
