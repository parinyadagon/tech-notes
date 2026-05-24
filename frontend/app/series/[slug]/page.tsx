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
      <section className="mx-auto max-w-3xl px-4 sm:px-6 pt-12 pb-16">
        <Link
          href="/series"
          className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground transition-colors hover:text-foreground">
          <ArrowLeft size={12} /> All series
        </Link>

        <header className="mt-10 mb-10">
          <div className="font-mono text-[10px] uppercase tracking-wider text-muted-foreground mb-2">Series</div>
          <h1 className="text-3xl font-semibold tracking-tight text-foreground">{series.title}</h1>
          {series.description && <p className="mt-4 text-lg leading-relaxed text-muted-foreground">{series.description}</p>}
          <p className="mt-3 font-mono text-xs text-muted-foreground">{articles.length} parts</p>
        </header>

        {articles.length === 0 ? (
          <p className="text-sm text-muted-foreground">No articles in this series yet.</p>
        ) : (
          <ol className="space-y-3">
            {articles.map((article, i) => (
              <li key={article.id}>
                <Link
                  href={`/articles/${article.slug}`}
                  className="group flex items-start gap-4 rounded-md border border-border p-5 transition-colors hover:bg-accent">
                  <span className="mt-0.5 font-mono text-sm text-muted-foreground shrink-0 w-5">{i + 1}</span>
                  <div className="min-w-0 flex-1">
                    <p className="font-medium text-foreground group-hover:underline underline-offset-4 leading-snug">{article.title}</p>
                    {article.description && <p className="mt-1 text-sm text-muted-foreground line-clamp-2">{article.description}</p>}
                    <time dateTime={article.date} className="mt-2 block font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                      {formatDate(article.date)}
                    </time>
                  </div>
                </Link>
              </li>
            ))}
          </ol>
        )}
      </section>
    </SiteShell>
  );
}
