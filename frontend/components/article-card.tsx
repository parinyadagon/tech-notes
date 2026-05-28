import Link from "next/link";
import { Eye, Layers } from "lucide-react";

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
      className="group block rounded-lg border border-border/50 bg-card p-5 transition-all duration-200 hover:border-border hover:-translate-y-0.5 hover:shadow-md">
      {showSeries && article.series && (
        <div className="mb-2.5 flex items-center gap-2">
          <span className="inline-flex items-center gap-1.5 rounded-full bg-primary/8 px-2.5 py-0.5 font-mono text-[10px] uppercase tracking-wider text-primary ring-1 ring-primary/20">
            <Layers size={9} />
            {article.series.title} · Part {article.series.position}
          </span>
        </div>
      )}
      <h3 className="text-[1.0625rem] font-medium leading-snug text-foreground group-hover:underline underline-offset-4">{article.title}</h3>
      {article.description && <p className="mt-1.5 line-clamp-2 text-[0.9375rem] text-muted-foreground">{article.description}</p>}
      {showMeta && (
        <div className="mt-3 flex flex-wrap items-center gap-x-3 gap-y-1.5">
          <time dateTime={article.date} className="font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
            {formatDate(article.date)}
          </time>
          {article.reading_time && <span className="font-mono text-[11px] text-muted-foreground">· {article.reading_time}</span>}
          <span className="inline-flex items-center gap-1 font-mono text-[11px] text-muted-foreground">
            <Eye size={11} />
            {formatViews(article.view_count ?? 0)} views
          </span>
          {article.tags && article.tags.length > 0 && (
            <>
              <span className="h-3 w-px bg-border" />
              {article.tags.map((tag) => (
                <span
                  key={tag.id}
                  className="rounded-full border border-border px-2 py-0.5 font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                  {tag.name}
                </span>
              ))}
            </>
          )}
        </div>
      )}
      {!showMeta && (
        <time dateTime={article.date} className="mt-3 block font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
          {formatDate(article.date)}
        </time>
      )}
    </Link>
  );
}
