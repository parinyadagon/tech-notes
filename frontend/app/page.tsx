import Link from "next/link";
import { Layers } from "lucide-react";
import { SiteShell } from "@/components/site-shell";
import { Pagination } from "@/components/pagination";
import { getArticles } from "@/lib/api.server";
import { SITE_URL } from "@/lib/config";

const PAGE_SIZE = 5;

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("en-US", {
    month: "short",
    day: "2-digit",
    year: "numeric",
  });
}

export default async function HomePage({ searchParams }: { searchParams: Promise<{ page?: string }> }) {
  const { page: pageParam } = await searchParams;
  const page = Math.max(1, Number(pageParam ?? "1") || 1);

  const { data: articlesRaw, total } = await getArticles(page, PAGE_SIZE);
  const articles = articlesRaw ?? [];
  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE));

  return (
    <SiteShell>
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{
          __html: JSON.stringify({
            "@context": "https://schema.org",
            "@type": "Blog",
            name: "Tech Notes",
            description: "Writing about high-performance systems, software architecture, and AI.",
            url: SITE_URL,
            blogArticle: articles.slice(0, 10).map((article) => ({
              "@type": "BlogArticleing",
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
            {articles.map((article) => (
              <li key={article.id}>
                <Link
                  href={`/articles/${article.slug}`}
                  className="group block rounded-lg border border-border/60 p-5 transition-all hover:border-border hover:bg-muted/30 hover:shadow-sm">
                  {article.series && (
                    <div className="mb-2 inline-flex items-center gap-1.5 font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                      <Layers size={10} />
                      {article.series.title} · Part {article.series.position}
                    </div>
                  )}
                  <h3 className="text-base font-medium leading-snug text-foreground group-hover:underline underline-offset-4">{article.title}</h3>
                  {article.description && <p className="mt-1.5 line-clamp-2 text-sm text-muted-foreground">{article.description}</p>}
                  <div className="mt-3 flex flex-wrap items-center gap-x-3 gap-y-1.5">
                    <time dateTime={article.date} className="font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                      {formatDate(article.date)}
                    </time>
                    {article.reading_time && <span className="font-mono text-[11px] text-muted-foreground">· {article.reading_time}</span>}
                    {article.tags.length > 0 && <span className="h-3 w-px bg-border" />}
                    {article.tags.map((tag) => (
                      <span
                        key={tag.id}
                        className="rounded-full border border-border px-2 py-0.5 font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                        {tag.name}
                      </span>
                    ))}
                  </div>
                </Link>
              </li>
            ))}
          </ul>

          <Pagination currentPage={page} totalPages={totalPages} to="/" />
        </section>
      </div>
    </SiteShell>
  );
}
