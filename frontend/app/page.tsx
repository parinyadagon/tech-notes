import { headers } from "next/headers";
import { SiteShell } from "@/components/site-shell";
import { Pagination } from "@/components/pagination";
import { ArticleCard } from "@/components/article-card";
import { getArticles } from "@/lib/api.server";
import { SITE_URL } from "@/lib/config";

const PAGE_SIZE = 5;

export const revalidate = 300;

export default async function HomePage({ searchParams }: { searchParams: Promise<{ page?: string }> }) {
  const nonce = (await headers()).get("x-nonce") ?? undefined;
  const { page: pageParam } = await searchParams;
  const page = Math.max(1, Number(pageParam ?? "1") || 1);

  const { data: articlesRaw, total } = await getArticles(page, PAGE_SIZE);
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
        <section className="pt-20 pb-16">
          <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Tech Notes</p>
          <h1 className="mt-4 max-w-2xl text-3xl font-semibold leading-tight tracking-tight text-foreground sm:text-4xl">
            Writing about high-performance systems, software architecture, and AI.
          </h1>
          <p className="mt-5 max-w-xl text-base leading-relaxed text-muted-foreground">
            Short essays and field notes from building software that has to be fast, durable, and worth using.
          </p>
        </section>

        <section className="border-t border-border pt-8">
          <h2 className="sr-only">Articles</h2>
          <ul className="space-y-3">
            {articles.map((article, index) => (
              <li key={article.id} className="content-reveal" style={{ animationDelay: `${80 + index * 60}ms` }}>
                <ArticleCard article={article} />
              </li>
            ))}
          </ul>

          <Pagination currentPage={page} totalPages={totalPages} to="/" />
        </section>
      </div>
    </SiteShell>
  );
}
