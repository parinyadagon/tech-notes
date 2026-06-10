import Link from "next/link";
import { notFound } from "next/navigation";
import type { Metadata } from "next";
import { headers } from "next/headers";
import { ArrowLeft } from "lucide-react";
import { SiteShell } from "@/components/site-shell";
import { ArticleCard } from "@/components/article-card";
import { getSeries } from "@/lib/api.server";
import { SITE_URL } from "@/lib/config";
import { SITE_LANGUAGE, SITE_NAME } from "@/lib/seo";

export const revalidate = 300;

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const { slug } = await params;
  try {
    const series = await getSeries(slug);
    const description = series.description || `Read the ${series.title} series on Tech Notes.`;
    return {
      title: series.title,
      description,
      alternates: { canonical: `/series/${slug}` },
      openGraph: {
        title: `${series.title} โ€” Tech Notes`,
        description,
        url: `/series/${slug}`,
        images: [{ url: "/opengraph-image", width: 1200, height: 630, alt: `${series.title} โ€” Tech Notes` }],
      },
      twitter: {
        card: "summary_large_image",
        title: `${series.title} โ€” Tech Notes`,
        description,
        images: ["/opengraph-image"],
      },
    };
  } catch {
    return { title: "Series Not Found" };
  }
}

export default async function SeriesDetailPage({ params }: { params: Promise<{ slug: string }> }) {
  const nonce = (await headers()).get("x-nonce") ?? undefined;
  const { slug } = await params;
  let series;
  try {
    series = await getSeries(slug);
  } catch {
    notFound();
  }

  const articles = series.articles ?? [];
  const seriesUrl = `${SITE_URL}/series/${series.slug}`;

  return (
    <SiteShell>
      <div className="mx-auto max-w-3xl px-4 sm:px-6 pt-8 pb-16 sm:pt-10 sm:pb-20 lg:pt-12">
        <script
          nonce={nonce}
          suppressHydrationWarning
          type="application/ld+json"
          dangerouslySetInnerHTML={{
            __html: JSON.stringify({
              "@context": "https://schema.org",
              "@graph": [
                {
                  "@type": "CollectionPage",
                  "@id": `${seriesUrl}#collection`,
                  name: series.title,
                  description: series.description,
                  url: seriesUrl,
                  inLanguage: SITE_LANGUAGE,
                  isPartOf: {
                    "@type": "WebSite",
                    "@id": `${SITE_URL}/#website`,
                    name: SITE_NAME,
                  },
                  mainEntity: {
                    "@type": "ItemList",
                    itemListElement: articles.map((article, index) => ({
                      "@type": "ListItem",
                      position: index + 1,
                      url: `${SITE_URL}/articles/${article.slug}`,
                      name: article.title,
                    })),
                  },
                },
                {
                  "@type": "BreadcrumbList",
                  itemListElement: [
                    {
                      "@type": "ListItem",
                      position: 1,
                      name: "Series",
                      item: `${SITE_URL}/series`,
                    },
                    {
                      "@type": "ListItem",
                      position: 2,
                      name: series.title,
                      item: seriesUrl,
                    },
                  ],
                },
              ],
            }),
          }}
        />
        <Link
          href="/series"
          className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground transition-colors hover:text-foreground">
          <ArrowLeft size={12} /> All series
        </Link>

        {/* Header */}
        <header className="mt-8 mb-10 sm:mt-10 sm:mb-12">
          <p className="font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
            Series / {articles.length} {articles.length === 1 ? "part" : "parts"}
          </p>
          <h1 className="mt-4 text-h1 font-bold text-foreground">{series.title}</h1>
          {series.description && <p className="mt-4 text-lg leading-relaxed text-muted-foreground">{series.description}</p>}
        </header>

        {/* Timeline */}
        {articles.length === 0 ? (
          <p className="rounded-md border border-dashed border-border p-8 text-center text-sm text-muted-foreground">No articles in this series yet.</p>
        ) : (
          <ol className="relative space-y-4">
            {/* Connecting line */}
            <div
              aria-hidden
              className="pointer-events-none absolute left-4.75 top-5 bottom-5 w-px bg-linear-to-b from-muted-foreground/30 via-muted-foreground/15 to-transparent"
            />
            {articles.map((article, i) => (
              <li key={article.id} className="content-reveal relative pl-12" style={{ animationDelay: `${80 + i * 60}ms` }}>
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
