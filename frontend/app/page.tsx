import { headers } from "next/headers";
import { SiteShell } from "@/components/site-shell";
import { Pagination } from "@/components/pagination";
import { ArticleCard } from "@/components/article-card";
import { ArticleSearchForm } from "@/components/article-search-form";
import { getArticles } from "@/lib/api.server";
import { SITE_URL } from "@/lib/config";

const PAGE_SIZE = 5;

export const revalidate = 300;

export default async function HomePage({ searchParams }: { searchParams: Promise<{ page?: string; search?: string }> }) {
  const nonce = (await headers()).get("x-nonce") ?? undefined;
  const { page: pageParam, search: searchParam } = await searchParams;
  const page = Math.max(1, Number(pageParam ?? "1") || 1);
  const search = searchParam?.trim() || undefined;

  const { data: articlesRaw, total } = await getArticles(page, PAGE_SIZE, undefined, search);
  const articles = articlesRaw ?? [];
  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE));

  return (
    <SiteShell>
      <script
        nonce={nonce}
        suppressHydrationWarning
        type="application/ld+json"
        dangerouslySetInnerHTML={{
          __html: JSON.stringify({
            "@context": "https://schema.org",
            "@type": "Blog",
            name: "Tech Notes",
            description: "Writing about high-performance systems, software architecture, and AI.",
            url: SITE_URL,
            blogArticle: articles.slice(0, 10).map((article) => ({
              "@type": "BlogPosting",
              headline: article.title,
              description: article.description,
              datePublished: article.date,
              url: `${SITE_URL}/articles/${article.slug}`,
            })),
          }),
        }}
      />
      <div className="mx-auto max-w-3xl px-4 sm:px-6">
        <section className="pt-12 pb-12 sm:pt-16 sm:pb-14 lg:pt-20 lg:pb-16">
          <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Tech Notes</p>
          <h1 className="mt-4 max-w-2xl text-3xl font-semibold leading-tight tracking-tight text-foreground sm:text-4xl">
            Writing about high-performance systems, software architecture, and AI.
          </h1>
          <p className="mt-5 max-w-xl text-base leading-relaxed text-muted-foreground">
            Short essays and field notes from building software that has to be fast, durable, and worth using.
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

          {articles.length === 0 ? (
            <p className="rounded-md border border-dashed border-border p-8 text-center text-sm text-muted-foreground">
              {search ? "No articles matched your search." : "No articles yet."}
            </p>
          ) : (
            <ul className="space-y-3">
              {articles.map((article, index) => (
                <li key={article.id} className="content-reveal" style={{ animationDelay: `${80 + index * 60}ms` }}>
                  <ArticleCard article={article} />
                </li>
              ))}
            </ul>
          )}

          <Pagination currentPage={page} totalPages={totalPages} to="/" query={{ search }} />
        </section>
      </div>
    </SiteShell>
  );
}
