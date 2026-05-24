import Link from "next/link";
import { notFound } from "next/navigation";
import type { Metadata } from "next";
import { ArrowLeft } from "lucide-react";
import { SiteShell } from "@/components/site-shell";
import { getSeries } from "@/lib/api.server";

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const { slug } = await params;
  try {
    const series = await getSeries(slug);
    return {
      title: series.title,
      description: series.description,
      alternates: { canonical: `/series/${slug}` },
    };
  } catch {
    return { title: "Series Not Found" };
  }
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("en-US", { month: "short", day: "2-digit", year: "numeric" });
}

export default async function SeriesDetailPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  let series;
  try {
    series = await getSeries(slug);
  } catch {
    notFound();
  }

  const articles = series.articles ?? [];

  return (
    <SiteShell>
      <div className="mx-auto max-w-3xl px-4 sm:px-6 pt-12 pb-20">
        <Link
          href="/series"
          className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground transition-colors hover:text-foreground">
          <ArrowLeft size={12} /> All series
        </Link>

        {/* Header */}
        <header className="mt-10 mb-12">
          <p className="font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
            Series · {articles.length} {articles.length === 1 ? "part" : "parts"}
          </p>
          <h1 className="mt-4 text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">{series.title}</h1>
          {series.description && <p className="mt-4 text-lg leading-relaxed text-muted-foreground">{series.description}</p>}
        </header>

        {/* Timeline */}
        {articles.length === 0 ? (
          <p className="text-sm text-muted-foreground">No articles in this series yet.</p>
        ) : (
          <ol className="relative space-y-4">
            {/* Connecting line */}
            <div aria-hidden className="pointer-events-none absolute left-[19px] top-5 bottom-5 w-px bg-gradient-to-b from-border to-transparent" />
            {articles.map((article, i) => (
              <li key={article.id} className="relative pl-12">
                {/* Numbered dot */}
                <div className="absolute left-0 top-1 flex h-10 w-10 items-center justify-center rounded-full border-2 border-border bg-background font-mono text-xs font-bold text-muted-foreground">
                  {i + 1}
                </div>
                <Link
                  href={`/articles/${article.slug}`}
                  className="group block rounded-lg border border-border/60 p-5 transition-all hover:border-border hover:bg-muted/30 hover:shadow-sm">
                  <p className="font-medium leading-snug text-foreground group-hover:underline underline-offset-4">{article.title}</p>
                  {article.description && <p className="mt-1.5 line-clamp-2 text-sm text-muted-foreground">{article.description}</p>}
                  <time dateTime={article.date} className="mt-3 block font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                    {formatDate(article.date)}
                  </time>
                </Link>
              </li>
            ))}
          </ol>
        )}
      </div>
    </SiteShell>
  );
}
