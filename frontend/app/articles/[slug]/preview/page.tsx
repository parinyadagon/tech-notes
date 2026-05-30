import Link from "next/link";
import { notFound } from "next/navigation";
import type { Metadata } from "next";
import { headers } from "next/headers";
import { ArrowLeft, ArrowRight, Eye } from "lucide-react";
import { SiteShell } from "@/components/site-shell";

import { ReadingProgress } from "@/components/reading-progress";
import { getSecureArticle, getSecureArticles, type Article } from "@/lib/api.server";
import { SITE_URL } from "@/lib/config";
import { ShareButtons } from "@/components/share-buttons";
import { ArticleContent } from "@/components/post-content";

export const metadata: Metadata = {
  title: "Preview article",
  description: "Preview a secure Tech Notes article before publishing.",
  robots: { index: false },
};

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("en-US", { month: "short", day: "2-digit", year: "numeric" });
}

function formatViews(count: number) {
  return new Intl.NumberFormat("en-US", { notation: count >= 10000 ? "compact" : "standard" }).format(count);
}

function findSiblings(all: Article[], slug: string) {
  const sorted = [...all].sort((a, b) => (a.date < b.date ? 1 : -1));
  const idx = sorted.findIndex((a) => a.slug === slug);
  return {
    previous: idx < sorted.length - 1 ? sorted[idx + 1] : null,
    next: idx > 0 ? sorted[idx - 1] : null,
  };
}

export default async function ArticlePreviewPage({ params }: { params: Promise<{ slug: string }> }) {
  const nonce = (await headers()).get("x-nonce") ?? undefined;
  const { slug } = await params;
  let article: Article;
  try {
    article = await getSecureArticle(slug);
  } catch {
    notFound();
  }

  const { data: allRaw } = article.series ? { data: null } : await getSecureArticles(1, 1000, undefined, "published");
  const all = allRaw ?? [];
  const { previous, next } = findSiblings(all, slug);

  return (
    <SiteShell>
      <ReadingProgress />
      <article className="mx-auto max-w-3xl px-4 sm:px-6 pt-8 pb-14 sm:pt-10 sm:pb-16 lg:pt-12">
        <script
          nonce={nonce}
          suppressHydrationWarning
          type="application/ld+json"
          dangerouslySetInnerHTML={{
            __html: JSON.stringify({
              "@context": "https://schema.org",
              "@type": "BlogArticle",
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
          href={`/secure/articles/${slug}`}
          className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground transition-colors hover:text-foreground">
          <ArrowLeft size={12} /> Back to edit
        </Link>
        <header className="mt-8 mb-10 border-b border-border pb-6 sm:mt-10 sm:mb-12 sm:pb-8 lg:mt-12">
          <h1 className="max-w-3xl text-3xl font-semibold leading-tight text-foreground sm:text-4xl">{article.title}</h1>
          <div className="mt-5 flex flex-wrap items-center gap-x-3 gap-y-2 font-mono text-xs uppercase tracking-wider text-muted-foreground">
            <time dateTime={article.date}>{formatDate(article.date)}</time>
            <span aria-hidden="true" className="text-border">
              /
            </span>
            <span>{article.reading_time}</span>
            <span aria-hidden="true" className="text-border">
              /
            </span>
            <span className="inline-flex items-center gap-1.5">
              <Eye size={12} />
              {formatViews(article.view_count)} views
            </span>
          </div>
          {article.tags && article.tags.length > 0 && (
            <div className="mt-4 flex flex-wrap gap-2">
              {article.tags.map((tag) => (
                <span key={tag.id} className="rounded-full border border-border px-2.5 py-1 font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                  {tag.name}
                </span>
              ))}
            </div>
          )}
        </header>
        <ArticleContent source={article.content} />
        <ShareButtons url={`${SITE_URL}/articles/${article.slug}`} title={article.title} />
        {article.series ? (
          <nav aria-label="Series navigation" className="mt-16 grid grid-cols-1 gap-3 border-t border-border pt-8 sm:grid-cols-2 sm:gap-6">
            {article.series.prev ? (
              <Link
                href={`/articles/${article.series.prev.slug}/preview`}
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
                href={`/articles/${article.series.next.slug}/preview`}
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
          <nav aria-label="Article navigation" className="mt-16 grid grid-cols-1 gap-3 border-t border-border pt-8 sm:grid-cols-2 sm:gap-6">
            {previous ? (
              <Link
                href={`/articles/${previous.slug}/preview`}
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
                href={`/articles/${next.slug}/preview`}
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
