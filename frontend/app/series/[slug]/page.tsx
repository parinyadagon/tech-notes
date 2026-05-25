import Link from "next/link";
import { notFound } from "next/navigation";
import type { Metadata } from "next";
import { ArrowLeft } from "lucide-react";
import { SiteShell } from "@/components/site-shell";
import { ArticleCard } from "@/components/article-card";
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
            <div
              aria-hidden
              className="pointer-events-none absolute left-4.75 top-5 bottom-5 w-px bg-linear-to-b from-muted-foreground/30 via-muted-foreground/15 to-transparent"
            />
            {articles.map((article, i) => (
              <li key={article.id} className="relative pl-12">
                {/* Numbered dot */}
                <div className="absolute left-0 top-1 flex h-10 w-10 items-center justify-center rounded-full border-2 border-muted-foreground/40 bg-card font-mono text-xs font-bold text-muted-foreground">
                  {i + 1}
                </div>
                <ArticleCard article={article} showSeries={false} showMeta={false} />
              </li>
            ))}
          </ol>
        )}
      </div>
    </SiteShell>
  );
}
