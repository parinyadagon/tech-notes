import Link from "next/link";
import { notFound } from "next/navigation";
import type { Metadata } from "next";
import { ArrowLeft, Globe } from "lucide-react";
import { getSecureArticle } from "@/lib/api.server";
import { ArticleContent } from "@/components/post-content";
import { buttonVariants } from "@/components/ui/button";

export const metadata: Metadata = {
  title: "Preview article",
  description: "Preview a secure Tech Notes article before publishing.",
  robots: { index: false },
};

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("en-US", { month: "short", day: "2-digit", year: "numeric" });
}

export default async function ArticlePreviewPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;

  let article;
  try {
    article = await getSecureArticle(slug);
  } catch {
    notFound();
  }

  return (
    <div>
      {/* Preview banner */}
      <div className="mb-8 flex items-center justify-between gap-4 rounded-lg border border-dashed border-border bg-muted/50 px-4 py-3">
        <div className="flex items-center gap-3">
          <Link
            href={`/secure/articles/${slug}`}
            className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground hover:text-foreground">
            <ArrowLeft size={12} /> Back to edit
          </Link>
          <span className="text-border">·</span>
          <span
            className={`rounded px-1.5 py-0.5 font-mono text-[10px] uppercase tracking-wider ${
              article.status === "published"
                ? "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400"
                : "bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400"
            }`}>
            {article.status}
          </span>
        </div>
        {article.status === "published" && (
          <Link href={`/articles/${slug}`} target="_blank" className={buttonVariants({ variant: "outline", size: "sm" })}>
            <Globe size={14} />
            View live
          </Link>
        )}
      </div>

      {/* Article */}
      <article>
        <header className="mb-10">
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
      </article>
    </div>
  );
}
