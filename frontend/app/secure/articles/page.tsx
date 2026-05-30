import Link from "next/link";
import { Eye, Layers, Pencil, Plus } from "lucide-react";
import { buttonVariants } from "@/components/ui/button";
import { ArticleSearchForm } from "@/components/article-search-form";
import { getSecureArticles } from "@/lib/api.server";
import { ArticleStatusTabs } from "./_components/article-status-tabs";
import { DeleteArticleButton } from "./_components/delete-post-button";

export default async function SecureArticlesPage({ searchParams }: { searchParams: Promise<{ status?: string; search?: string }> }) {
  const { status, search: searchParam } = await searchParams;
  const search = searchParam?.trim() || undefined;
  const { data: articlesRaw } = await getSecureArticles(1, 200, undefined, status, search);
  const articles = articlesRaw ?? [];
  const sorted = [...articles].sort((a, b) => (a.date < b.date ? 1 : -1));

  return (
    <section>
      <div className="mb-6 flex items-center justify-between">
        <h2 className="text-lg font-medium text-foreground">Articles</h2>
        <Link href="/secure/articles/new" className={buttonVariants({ size: "sm" })}>
          <Plus size={14} /> New article
        </Link>
      </div>

      <div className="mb-4 flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <ArticleStatusTabs status={status} search={search} />
        <ArticleSearchForm action="/secure/articles" status={status} search={search} compact />
      </div>

      {sorted.length === 0 ? (
        <p className="rounded-md border border-dashed border-border p-8 text-center text-sm text-muted-foreground">
          {search ? "No articles matched your search." : "No articles yet. Create one to get started."}
        </p>
      ) : (
        <ul className="divide-y divide-border border-y border-border">
          {sorted.map((article) => (
            <li key={article.id} className="flex items-center justify-between gap-4 py-4">
              <div className="min-w-0 flex-1">
                {article.series && (
                  <div className="mb-0.5 inline-flex items-center gap-1 font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                    <Layers size={9} />
                    {article.series.title} · Part {article.series.position}
                  </div>
                )}
                <div className="flex items-center gap-2">
                  <p className="truncate text-sm font-medium text-foreground">{article.title}</p>
                  <span
                    className={`shrink-0 rounded px-1.5 py-0.5 font-mono text-[10px] uppercase tracking-wider ${
                      article.status === "published"
                        ? "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400"
                        : "bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400"
                    }`}>
                    {article.status}
                  </span>
                  <span className="inline-flex shrink-0 items-center gap-1 font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                    <Eye size={11} />
                    {article.view_count.toLocaleString("en-US")} views
                  </span>
                </div>
                <p className="mt-1 font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                  {article.date} · {article.slug}
                </p>
              </div>
              <div className="flex shrink-0 gap-2">
                <Link href={"/secure/articles/" + article.slug} className={buttonVariants({ size: "sm", variant: "outline" })}>
                  <Pencil size={14} /> Edit
                </Link>
                <DeleteArticleButton slug={article.slug} title={article.title} />
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
