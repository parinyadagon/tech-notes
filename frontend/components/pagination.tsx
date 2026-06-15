"use client";

import Link from "next/link";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { cn } from "@/lib/utils";

type PaginationProps = {
  currentPage: number;
  totalPages: number;
  to: "/" | "/projects" | "/secure/article-jobs";
  query?: Record<string, string | undefined>;
  onPageChange?: (page: number) => void;
  pendingPage?: number | null;
};

function getPageItems(current: number, total: number): Array<number | "ellipsis"> {
  if (total <= 7) {
    return Array.from({ length: total }, (_, i) => i + 1);
  }
  const items: Array<number | "ellipsis"> = [1];
  const start = Math.max(2, current - 1);
  const end = Math.min(total - 1, current + 1);
  if (start > 2) items.push("ellipsis");
  for (let i = start; i <= end; i++) items.push(i);
  if (end < total - 1) items.push("ellipsis");
  items.push(total);
  return items;
}

function getHref(to: PaginationProps["to"], page: number, query?: PaginationProps["query"]) {
  const params = new URLSearchParams();
  if (page > 1) params.set("page", String(page));
  Object.entries(query ?? {}).forEach(([key, value]) => {
    if (value) params.set(key, value);
  });
  const qs = params.toString();
  return qs ? `${to}?${qs}` : to;
}

export function Pagination({ currentPage, totalPages, to, query, onPageChange, pendingPage = null }: PaginationProps) {
  if (totalPages <= 1) return null;

  const items = getPageItems(currentPage, totalPages);
  const hasPrev = currentPage > 1;
  const hasNext = currentPage < totalPages;
  const isClientControlled = Boolean(onPageChange);

  function controlClass(page?: number) {
    return cn(
      "inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground transition-colors hover:text-foreground disabled:pointer-events-none disabled:opacity-50",
      page && pendingPage === page ? "opacity-70" : "",
    );
  }

  function pageClass(item: number) {
    return cn(
      "inline-flex h-7 w-7 items-center justify-center rounded-md font-mono text-xs transition-colors disabled:pointer-events-none disabled:opacity-70",
      item === currentPage
        ? "bg-foreground text-background"
        : "text-muted-foreground hover:bg-accent hover:text-foreground",
    );
  }

  return (
    <nav
      aria-label="Pagination"
      className="mt-10 flex items-center justify-between border-t border-border pt-6"
    >
      {hasPrev ? (
        isClientControlled ? (
          <button type="button" className={controlClass(currentPage - 1)} disabled={pendingPage !== null} onClick={() => onPageChange?.(currentPage - 1)}>
            <ChevronLeft size={14} /> Prev
          </button>
        ) : (
          <Link href={getHref(to, currentPage - 1, query)} className={controlClass(currentPage - 1)}>
            <ChevronLeft size={14} /> Prev
          </Link>
        )
      ) : (
        <span className="invisible" aria-hidden />
      )}

      <div className="flex items-center gap-1">
        {items.map((item, idx) =>
          item === "ellipsis" ? (
            <span key={`ellipsis-${idx}`} className="px-1 font-mono text-xs text-muted-foreground">
              ...
            </span>
          ) : (
            isClientControlled ? (
              <button key={item} type="button" className={pageClass(item)} disabled={pendingPage !== null || item === currentPage} onClick={() => onPageChange?.(item)}>
                {item}
              </button>
            ) : (
              <Link key={item} href={getHref(to, item, query)} className={pageClass(item)}>
                {item}
              </Link>
            )
          ),
        )}
      </div>

      {hasNext ? (
        isClientControlled ? (
          <button type="button" className={controlClass(currentPage + 1)} disabled={pendingPage !== null} onClick={() => onPageChange?.(currentPage + 1)}>
            Next <ChevronRight size={14} />
          </button>
        ) : (
          <Link href={getHref(to, currentPage + 1, query)} className={controlClass(currentPage + 1)}>
            Next <ChevronRight size={14} />
          </Link>
        )
      ) : (
        <span className="invisible" aria-hidden />
      )}
    </nav>
  );
}
