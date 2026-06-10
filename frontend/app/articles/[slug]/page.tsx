import Link from "next/link";
import { notFound } from "next/navigation";
import type { Metadata } from "next";
import { headers } from "next/headers";
import { ArrowLeft, ArrowRight, Eye } from "lucide-react";
import { SiteShell } from "@/components/site-shell";

import { ReadingProgress } from "@/components/reading-progress";
import { ArticleViewTracker } from "@/components/article-view-tracker";
import { getArticle, getArticles, type Article } from "@/lib/api.server";
import { SITE_URL } from "@/lib/config";
import { getArticleAuthorName, getArticleKeywords, SITE_LANGUAGE, SITE_LOCALE, SITE_NAME } from "@/lib/seo";
import { ShareButtons } from "@/components/share-buttons";
import { ArticleContent } from "@/components/post-content";

export const revalidate = 300;

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const { slug } = await params;
  try {
    const article = await getArticle(slug);
    const description = article.description || `Read ${article.title} on Tech Notes by Parinya.`;
    const authorName = getArticleAuthorName(article);
    const keywords = getArticleKeywords(article);
    return {
      title: article.title,
      description,
      keywords,
      alternates: { canonical: `/articles/${slug}` },
      openGraph: {
        type: "article",
        locale: SITE_LOCALE,
        siteName: SITE_NAME,
        title: article.title,
        description,
        url: `/articles/${slug}`,
        publishedTime: article.date,
        modifiedTime: article.updated_at,
        authors: [authorName],
        tags: article.tags.map((t) => t.name),
        images: [{ url: `/articles/${slug}/opengraph-image`, width: 1200, height: 630, alt: article.title }],
      },
      twitter: {
        card: "summary_large_image",
        title: article.title,
        description,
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

export default async function ArticlePage({ params }: { params: Promise<{ slug: string }> }) {
  const nonce = (await headers()).get("x-nonce") ?? undefined;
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
  const articleUrl = `${SITE_URL}/articles/${article.slug}`;
  const articleImageUrl = `${articleUrl}/opengraph-image`;
  const authorName = getArticleAuthorName(article);
  const keywords = getArticleKeywords(article);

  return (
    <SiteShell>
      <ReadingProgress />
      <ArticleViewTracker slug={article.slug} />
      <article className="mx-auto max-w-3xl px-4 sm:px-6 pt-8 pb-14 sm:pt-10 sm:pb-16 lg:pt-12">
        <script
          nonce={nonce}
          suppressHydrationWarning
          type="application/ld+json"
          dangerouslySetInnerHTML={{
            __html: JSON.stringify({
              "@context": "https://schema.org",
              "@graph": [
                {
                  "@type": "BlogPosting",
                  "@id": `${articleUrl}#article`,
                  headline: article.title,
                  description: article.description,
                  datePublished: article.date,
                  dateModified: article.updated_at,
                  inLanguage: SITE_LANGUAGE,
                  url: articleUrl,
                  image: articleImageUrl,
                  mainEntityOfPage: {
                    "@type": "WebPage",
                    "@id": articleUrl,
                  },
                  isPartOf: {
                    "@type": "Blog",
                    "@id": `${SITE_URL}/#blog`,
                    name: SITE_NAME,
                  },
                  author: { "@type": "Person", name: authorName, url: `${SITE_URL}/about` },
                  publisher: {
                    "@type": "Organization",
                    name: SITE_NAME,
                    logo: {
                      "@type": "ImageObject",
                      url: `${SITE_URL}/opengraph-image`,
                    },
                  },
                  articleSection: article.tags[0]?.name,
                  keywords: keywords.join(", "),
                },
                {
                  "@type": "BreadcrumbList",
                  itemListElement: [
                    {
                      "@type": "ListItem",
                      position: 1,
                      name: "Articles",
                      item: SITE_URL,
                    },
                    {
                      "@type": "ListItem",
                      position: 2,
                      name: article.title,
                      item: articleUrl,
                    },
                  ],
                },
              ],
            }),
          }}
        />
        <Link
          href="/"
          className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground transition-colors hover:text-foreground">
          <ArrowLeft size={12} /> Back to all articles
        </Link>
        <header className="mt-8 mb-10 border-b border-border pb-6 sm:mt-10 sm:mb-12 sm:pb-8 lg:mt-12">
          <h1 className="max-w-3xl text-3xl font-semibold leading-tight text-foreground sm:text-4xl">{article.title}</h1>
          <div className="mt-5 flex flex-wrap items-center gap-x-3 gap-y-2 font-mono text-xs uppercase tracking-wider text-muted-foreground">
            <span>By {authorName}</span>
            <span aria-hidden="true" className="text-border">
              /
            </span>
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
        <ShareButtons url={articleUrl} title={article.title} />
        {article.series ? (
          // Series navigation replaces date-based prev/next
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
