"use client";

import { useEffect, useMemo, useState, useTransition } from "react";

import { ArticleCard } from "@/components/article-card";
import { Pagination } from "@/components/pagination";
import type { Article, PagedResponse } from "@/lib/api.server";

type ArticleListSectionProps = {
  initialArticles: Article[];
  initialPage: number;
  initialTotal: number;
  pageSize: number;
  search?: string;
};

function getHref(page: number, search?: string) {
  const params = new URLSearchParams();
  if (page > 1) params.set("page", String(page));
  if (search) params.set("search", search);
  const qs = params.toString();
  return qs ? `/?${qs}` : "/";
}

export function ArticleListSection({
  initialArticles,
  initialPage,
  initialTotal,
  pageSize,
  search,
}: ArticleListSectionProps) {
  const [articles, setArticles] = useState(initialArticles);
  const [page, setPage] = useState(initialPage);
  const [total, setTotal] = useState(initialTotal);
  const [error, setError] = useState("");
  const [pendingPage, setPendingPage] = useState<number | null>(null);
  const [, startTransition] = useTransition();

  const totalPages = useMemo(() => Math.max(1, Math.ceil(total / pageSize)), [pageSize, total]);

  function loadPage(nextPage: number, options?: { replace?: boolean }) {
    if (nextPage === page || nextPage < 1 || nextPage > totalPages) return;
    setPendingPage(nextPage);
    setError("");

    startTransition(async () => {
      const params = new URLSearchParams({ page: String(nextPage), limit: String(pageSize) });
      if (search) params.set("search", search);

      try {
        const res = await fetch(`/api/articles?${params}`, { cache: "no-store" });
        if (!res.ok) throw new Error("Unable to load articles.");
        const body = (await res.json()) as PagedResponse<Article>;
        setArticles(body.data ?? []);
        setPage(body.page);
        setTotal(body.total);

        const href = getHref(body.page, search);
        if (options?.replace) window.history.replaceState(null, "", href);
        else window.history.pushState(null, "", href);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Unable to load articles.");
      } finally {
        setPendingPage(null);
      }
    });
  }

  useEffect(() => {
    function handlePopState() {
      const params = new URLSearchParams(window.location.search);
      const nextPage = Math.max(1, Number(params.get("page") ?? "1") || 1);
      loadPage(nextPage, { replace: true });
    }

    window.addEventListener("popstate", handlePopState);
    return () => window.removeEventListener("popstate", handlePopState);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [page, totalPages, search]);

  return (
    <div id="article-list" className={pendingPage ? "opacity-70 transition-opacity" : "transition-opacity"} aria-busy={pendingPage !== null}>
      {error && <p className="mb-4 rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{error}</p>}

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

      <Pagination
        currentPage={page}
        totalPages={totalPages}
        to="/"
        query={{ search }}
        pendingPage={pendingPage}
        onPageChange={loadPage}
      />
    </div>
  );
}
