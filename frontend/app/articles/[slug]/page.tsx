import Link from "next/link";
import { notFound } from "next/navigation";
import type { Metadata } from "next";
import { ArrowLeft, ArrowRight } from "lucide-react";
import { SiteShell } from "@/components/site-shell";

import { ReadingProgress } from "@/components/reading-progress";
import { getArticle, getArticles, type Article } from "@/lib/api.server";
import { SITE_URL } from "@/lib/config";
import { ShareButtons } from "@/components/share-buttons";
import { ArticleContent } from "@/components/post-content";
import { SeriesBanner } from "@/components/series-banner";

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const { slug } = await params;
  try {
    const article = await getArticle(slug);
    return {
      title: article.title,
      description: article.description,
      alternates: { canonical: `/articles/${slug}` },
      openGraph: {
        type: "article",
        title: article.title,
        description: article.description,
        url: `/articles/${slug}`,
        publishedTime: article.date,
        authors: [SITE_URL],
        tags: article.tags.map((t) => t.name),
        images: [{ url: `/articles/${slug}/opengraph-image`, width: 1200, height: 630, alt: article.title }],
      },
      twitter: {
        card: "summary_large_image",
        title: article.title,
        description: article.description,
        images: [`/articles/${slug}/opengraph-image`],
      },
    };
  } catch {
    return { title: "Article Not Found" };
  }
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("en-US", { month: "short", day: "2-digit", year: "numeric" });
}

function findSiblings(all: Article[], slug: string) {
  const sorted = [...all].sort((a, b) => (a.date < b.date ? 1 : -1));
  const idx = sorted.findIndex((a) => a.slug === slug);
  return {
    previous: idx < sorted.length - 1 ? sorted[idx + 1] : null,
    next: idx > 0 ? sorted[idx - 1] : null,
  };
}

export default async function ArticlePage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  let article: Article;
  try {
    article = await getArticle(slug);
  } catch {
    notFound();
  }

  // Only fetch all articles for date-based siblings when not in a series
  // (series provides its own prev/next navigation)
  const { data: allRaw } = article.series ? { data: null } : await getArticles(1, 1000);
  const all = allRaw ?? [];
  const { previous, next } = findSiblings(all, slug);

  return (
    <SiteShell>
      <ReadingProgress />
      <article className="mx-auto max-w-3xl px-4 sm:px-6 pt-12 pb-16">
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{
            __html: JSON.stringify({
              "@context": "https://schema.org",
              "@type": "BlogArticleing",
              headline: article.title,
              description: article.description,
              datePublished: article.date,
              url: `${SITE_URL}/articles/${article.slug}`,
              author: { "@type": "Person", name: "Tech Notes" },
              keywords: article.tags.map((t) => t.name).join(", "),
            }),
          }}
        />
        <Link
          href="/"
          className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground transition-colors hover:text-foreground">
          <ArrowLeft size={12} /> Back to all articles
        </Link>
        {article.series && <SeriesBanner series={article.series} />}
        <header className="mt-10 mb-10">
          <div className="flex items-center gap-3 font-mono text-xs uppercase tracking-wider text-muted-foreground">
            <time dateTime={article.date}>{formatDate(article.date)}</time>
            <span className="text-border">·</span>
            <span>{article.reading_time}</span>
          </div>
          <h1 className="mt-4 text-3xl sm:text-4xl font-semibold leading-tight tracking-tight text-foreground">{article.title}</h1>
          <p className="mt-4 text-lg leading-relaxed text-muted-foreground">{article.description}</p>
          {article.tags && article.tags.length > 0 && (
            <div className="mt-4 flex flex-wrap gap-1.5">
              {article.tags.map((tag) => (
                <span
                  key={tag.id}
                  className="inline-block rounded-full border border-border px-2.5 py-0.5 font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                  {tag.name}
                </span>
              ))}
            </div>
          )}
        </header>
        <ArticleContent source={article.content} />
        <ShareButtons url={`${SITE_URL}/articles/${article.slug}`} title={article.title} />
        {article.series ? (
          // Series navigation — replaces date-based prev/next
          <nav aria-label="Series navigation" className="mt-16 grid grid-cols-1 gap-3 border-t border-border pt-8 sm:grid-cols-2 sm:gap-6">
            {article.series.prev ? (
              <Link
                href={"/articles/" + article.series.prev.slug}
                className="group flex flex-col gap-2 rounded-md border border-border p-5 transition-colors hover:bg-accent sm:items-start">
                <span className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground">
                  <ArrowLeft size={12} /> Previous in series
                </span>
                <span className="text-sm font-medium leading-snug text-foreground">{article.series.prev.title}</span>
              </Link>
            ) : (
              <div />
            )}
            {article.series.next ? (
              <Link
                href={"/articles/" + article.series.next.slug}
                className="group flex flex-col gap-2 rounded-md border border-border p-5 transition-colors hover:bg-accent sm:col-start-2 sm:items-end">
                <span className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground">
                  Next in series <ArrowRight size={12} />
                </span>
                <span className="text-sm font-medium leading-snug text-foreground">{article.series.next.title}</span>
              </Link>
            ) : (
              <div />
            )}
          </nav>
        ) : (
          // Default date-based navigation
          <nav aria-label="Article navigation" className="mt-16 grid grid-cols-1 gap-3 border-t border-border pt-8 sm:grid-cols-2 sm:gap-6">
            {previous ? (
              <Link
                href={"/articles/" + previous.slug}
                className="group flex flex-col gap-2 rounded-md border border-border p-5 transition-colors hover:bg-accent sm:items-start">
                <span className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground">
                  <ArrowLeft size={12} /> Previous
                </span>
                <span className="text-sm font-medium leading-snug text-foreground">{previous.title}</span>
                <time dateTime={previous.date} className="font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                  {formatDate(previous.date)}
                </time>
              </Link>
            ) : (
              <div />
            )}
            {next ? (
              <Link
                href={"/articles/" + next.slug}
                className="group flex flex-col gap-2 rounded-md border border-border p-5 transition-colors hover:bg-accent sm:col-start-2 sm:items-end">
                <span className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground">
                  Next <ArrowRight size={12} />
                </span>
                <span className="text-sm font-medium leading-snug text-foreground">{next.title}</span>
                <time dateTime={next.date} className="font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                  {formatDate(next.date)}
                </time>
              </Link>
            ) : (
              <div />
            )}
          </nav>
        )}
      </article>
    </SiteShell>
  );
}
