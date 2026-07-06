import type { Metadata } from "next";
import { headers } from "next/headers";
import { SiteShell } from "@/components/site-shell";
import { ArticleListSection } from "@/components/article-list-section";
import { ArticleSearchForm } from "@/components/article-search-form";
import { getArticles } from "@/lib/api.server";
import { SITE_URL } from "@/lib/config";
import { DEFAULT_AUTHOR_NAME, SITE_ALTERNATE_NAME, SITE_LANGUAGE, SITE_NAME } from "@/lib/seo";

const PAGE_SIZE = 5;

export const revalidate = 300;

function getListCanonical(page: number, search?: string) {
  const params = new URLSearchParams();
  if (page > 1) params.set("page", String(page));
  if (search) params.set("search", search);
  const qs = params.toString();
  return qs ? `/?${qs}` : "/";
}

export async function generateMetadata({
  searchParams,
}: {
  searchParams: Promise<{ page?: string; search?: string }>;
}): Promise<Metadata> {
  const { page: pageParam, search: searchParam } = await searchParams;
  const page = Math.max(1, Number(pageParam ?? "1") || 1);
  const search = searchParam?.trim() || undefined;

  if (search) {
    return {
      title: `Search results for "${search}"`,
      description: `Search results for ${search} on ${SITE_NAME}.`,
      alternates: { canonical: getListCanonical(page, search) },
      robots: { index: false, follow: true },
    };
  }

  if (page > 1) {
    return {
      title: `Articles - Page ${page}`,
      description: `Article archive page ${page} from ${SITE_NAME}.`,
      alternates: { canonical: getListCanonical(page) },
    };
  }

  return { alternates: { canonical: "/" } };
}

export default async function HomePage({ searchParams }: { searchParams: Promise<{ page?: string; search?: string }> }) {
  const nonce = (await headers()).get("x-nonce") ?? undefined;
  const { page: pageParam, search: searchParam } = await searchParams;
  const page = Math.max(1, Number(pageParam ?? "1") || 1);
  const search = searchParam?.trim() || undefined;

  const { data: articlesRaw, total } = await getArticles(page, PAGE_SIZE, undefined, search);
  const articles = articlesRaw ?? [];

  return (
    <SiteShell>
      <script
        nonce={nonce}
        suppressHydrationWarning
        type="application/ld+json"
        dangerouslySetInnerHTML={{
          __html: JSON.stringify({
            "@context": "https://schema.org",
            "@graph": [
              {
                "@type": "Person",
                "@id": `${SITE_URL}/about#person`,
                name: DEFAULT_AUTHOR_NAME,
                url: `${SITE_URL}/about`,
              },
              {
                "@type": "WebSite",
                "@id": `${SITE_URL}/#website`,
                name: SITE_NAME,
                alternateName: SITE_ALTERNATE_NAME,
                url: SITE_URL,
                inLanguage: SITE_LANGUAGE,
                publisher: { "@id": `${SITE_URL}/about#person` },
                potentialAction: {
                  "@type": "SearchAction",
                  target: `${SITE_URL}/?search={search_term_string}`,
                  "query-input": "required name=search_term_string",
                },
              },
              {
                "@type": "Blog",
                "@id": `${SITE_URL}/#blog`,
                name: SITE_NAME,
                description: "Short essays, technical notes, and lessons from building software.",
                url: SITE_URL,
                inLanguage: SITE_LANGUAGE,
                publisher: { "@id": `${SITE_URL}/about#person` },
                blogArticle: articles.slice(0, 10).map((article) => ({
                  "@type": "BlogPosting",
                  headline: article.title,
                  description: article.description,
                  datePublished: article.date,
                  dateModified: article.updated_at,
                  url: `${SITE_URL}/articles/${article.slug}`,
                })),
              },
            ],
          }),
        }}
      />
      <div className="mx-auto max-w-3xl px-4 sm:px-6">
        <section className="pt-12 pb-12 sm:pt-16 sm:pb-14 lg:pt-20 lg:pb-16">
          <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Tech Notes</p>
          <h1 className="mt-4 max-w-2xl text-3xl font-semibold leading-tight tracking-tight text-foreground sm:text-4xl">
            Notes on software, systems, and lessons learned while building.
          </h1>
          <p className="mt-5 max-w-xl text-base leading-relaxed text-muted-foreground">
            A writing archive for technical decisions, tradeoffs, debugging notes, and ideas that are easier to remember once they are written down.
          </p>
        </section>

        <section className="border-t border-border pt-8">
          <div className="mb-6 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
            <div>
              <h2 className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Articles</h2>
              {search && <p className="mt-1 text-sm text-muted-foreground">Search results for &ldquo;{search}&rdquo;</p>}
            </div>
            <ArticleSearchForm action="/" search={search} />
          </div>

          <ArticleListSection
            key={`${page}:${search ?? ""}`}
            initialArticles={articles}
            initialPage={page}
            initialTotal={total}
            pageSize={PAGE_SIZE}
            search={search}
          />
        </section>
      </div>
    </SiteShell>
  );
}
