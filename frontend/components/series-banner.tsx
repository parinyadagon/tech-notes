import Link from "next/link";
import { ArrowLeft, ArrowRight } from "lucide-react";
import type { SeriesSummary } from "@/lib/api.server";

export function SeriesBanner({ series }: { series: SeriesSummary }) {
  return (
    <div className="mb-10 rounded-md border border-border bg-muted/40 px-5 py-4">
      {/* Header */}
      <div className="mb-3 flex items-center gap-2">
        <span className="font-mono text-[10px] uppercase tracking-wider text-muted-foreground">Series</span>
        <span className="text-border">·</span>
        <Link href={`/series/${series.slug}`} className="text-sm font-medium text-foreground hover:underline underline-offset-4">
          {series.title}
        </Link>
      </div>

      {/* Dot navigation */}
      <div className="mb-3 flex items-center gap-1.5">
        {Array.from({ length: series.total }, (_, i) => (
          <span
            key={i}
            className={`h-1.5 w-1.5 rounded-full transition-colors ${i + 1 === series.position ? "bg-foreground" : "bg-border"}`}
            aria-hidden="true"
          />
        ))}
        <span className="ml-2 font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
          Part {series.position} of {series.total}
        </span>
      </div>

      {/* Prev / Next within series */}
      <div className="flex items-center justify-between gap-4">
        {series.prev ? (
          <Link
            href={`/articles/${series.prev.slug}`}
            className="group inline-flex max-w-[45%] items-center gap-1.5 text-xs text-muted-foreground transition-colors hover:text-foreground">
            <ArrowLeft size={12} className="shrink-0" />
            <span className="truncate">{series.prev.title}</span>
          </Link>
        ) : (
          <div />
        )}
        {series.next ? (
          <Link
            href={`/articles/${series.next.slug}`}
            className="group inline-flex max-w-[45%] items-center gap-1.5 text-xs text-muted-foreground transition-colors hover:text-foreground">
            <span className="truncate">{series.next.title}</span>
            <ArrowRight size={12} className="shrink-0" />
          </Link>
        ) : (
          <div />
        )}
      </div>
    </div>
  );
}
