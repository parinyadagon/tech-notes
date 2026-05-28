import Link from "next/link";
import { Clock, Eye, Layers } from "lucide-react";

type Tag = { id: number; name: string };
type SeriesSummary = { slug: string; title: string; position: number };

export type ArticleCardData = {
  id: number;
  slug: string;
  title: string;
  description?: string;
  date: string;
  reading_time?: string;
  view_count?: number;
  tags?: Tag[];
  series?: SeriesSummary;
};

type Props = {
  article: ArticleCardData;
  showSeries?: boolean;
  showMeta?: boolean;
};

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("en-US", {
    month: "short",
    day: "2-digit",
    year: "numeric",
  });
}

function formatViews(count: number) {
  return new Intl.NumberFormat("en-US", { notation: count >= 10000 ? "compact" : "standard" }).format(count);
}

export function ArticleCard({ article, showSeries = true, showMeta = true }: Props) {
  return (
    <Link
      href={`/articles/${article.slug}`}
      className="group block rounded-lg border border-border/50 bg-card px-5 py-4 transition-all duration-200 hover:-translate-y-0.5 hover:border-border hover:shadow-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background">
      <div className="flex items-start justify-between gap-4">
        <div className="min-w-0 flex-1">
          {showSeries && article.series && (
            <div className="mb-2 flex items-center gap-2">
              <span className="inline-flex max-w-full items-center gap-1.5 rounded-full border border-primary/35 bg-primary/12 px-2.5 py-1 font-mono text-[10px] uppercase tracking-wider text-primary shadow-sm shadow-primary/10">
                <Layers size={10} />
                <span className="truncate">
                  {article.series.title} / Part {article.series.position}
                </span>
              </span>
            </div>
          )}
          <h3 className="text-xl font-semibold leading-tight text-foreground decoration-muted-foreground underline-offset-4 group-hover:underline sm:text-2xl">
            {article.title}
          </h3>
          {article.description && <p className="mt-2 line-clamp-2 text-[0.9375rem] leading-6 text-muted-foreground">{article.description}</p>}
        </div>
      </div>
      {showMeta && (
        <div className="mt-4 border-t border-border/70 pt-3">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5 font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
            <time dateTime={article.date}>{formatDate(article.date)}</time>
            {article.reading_time && (
              <>
                <span aria-hidden="true" className="text-border">
                  /
                </span>
                <span className="inline-flex items-center gap-1.5">
                  <Clock size={11} />
                  {article.reading_time}
                </span>
              </>
            )}
            <span aria-hidden="true" className="text-border">
              /
            </span>
            <span className="inline-flex items-center gap-1.5">
              <Eye size={11} />
              {formatViews(article.view_count ?? 0)} views
            </span>
          </div>
          {article.tags && article.tags.length > 0 && (
            <div className="mt-3 flex flex-wrap gap-2">
              {article.tags.map((tag) => (
                <span key={tag.id} className="rounded-full border border-primary/20 bg-primary/8 px-2.5 py-1 font-mono text-[10px] uppercase tracking-wider text-primary/90">
                  {tag.name}
                </span>
              ))}
            </div>
          )}
        </div>
      )}
      {!showMeta && (
        <div className="mt-3 border-t border-border/70 pt-3">
          <time dateTime={article.date} className="font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
            {formatDate(article.date)}
          </time>
        </div>
      )}
    </Link>
  );
}
