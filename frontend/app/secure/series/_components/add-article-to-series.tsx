"use client";

import { useEffect, useRef, useState, useTransition } from "react";
import { useRouter } from "next/navigation";
import { ChevronLeft, ChevronRight, Loader2, Plus, RefreshCw, Search, X } from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { batchAssignArticlesAction, fetchAvailableArticlesAction, type ArticlePickerItem } from "@/app/actions/series";

const PAGE_SIZE = 12;

export function AddArticleToSeries({ seriesSlug, nextPosition, excludeSlugs }: { seriesSlug: string; nextPosition: number; excludeSlugs: string[] }) {
  const router = useRouter();
  const [open, setOpen] = useState(false);

  // Picker state
  const [articles, setArticles] = useState<ArticlePickerItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [searchInput, setSearchInput] = useState("");
  const [tagInput, setTagInput] = useState("");
  // Committed filter values (sent to server)
  const [search, setSearch] = useState("");
  const [tag, setTag] = useState("");

  // Selection persists across pages
  const [selected, setSelected] = useState<Set<string>>(new Set());

  const [fetching, startFetch] = useTransition();
  const [submitting, startSubmit] = useTransition();
  const debounceRef = useRef<ReturnType<typeof setTimeout>>(undefined);

  // Keep latest values accessible in effects without stale closures
  const stateRef = useRef({ page, search, tag, open });
  stateRef.current = { page, search, tag, open };

  // Auto-reload when an article is removed from the series (excludeSlugs shrinks)
  useEffect(() => {
    if (!stateRef.current.open) return;
    const { page: p, search: q, tag: t } = stateRef.current;
    load(p, q, t);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [excludeSlugs]);

  const totalPages = Math.ceil(total / PAGE_SIZE);

  function load(p: number, q: string, t: string) {
    startFetch(async () => {
      const res = await fetchAvailableArticlesAction({
        excludeSlugs,
        page: p,
        limit: PAGE_SIZE,
        ...(q ? { search: q } : {}),
        ...(t ? { tag: t } : {}),
      });
      setArticles(res.articles);
      setTotal(res.total);
      setPage(p);
    });
  }

  function handleOpen() {
    setOpen(true);
    setSelected(new Set());
    setPage(1);
    setSearchInput("");
    setTagInput("");
    setSearch("");
    setTag("");
    load(1, "", "");
  }

  function handleClose() {
    if (!submitting) setOpen(false);
  }

  function handleSearchChange(val: string) {
    setSearchInput(val);
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => {
      setSearch(val);
      load(1, val, tag);
    }, 400);
  }

  function handleTagChange(val: string) {
    setTagInput(val);
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => {
      setTag(val);
      load(1, search, val);
    }, 400);
  }

  function clearFilters() {
    setSearchInput("");
    setTagInput("");
    setSearch("");
    setTag("");
    load(1, "", "");
  }

  function toggleArticle(slug: string) {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(slug)) next.delete(slug);
      else next.add(slug);
      return next;
    });
  }

  function togglePage() {
    const pageSlugs = articles.map((a) => a.slug);
    const allSelected = pageSlugs.every((s) => selected.has(s));
    setSelected((prev) => {
      const next = new Set(prev);
      if (allSelected) {
        for (const s of pageSlugs) next.delete(s);
      } else {
        for (const s of pageSlugs) next.add(s);
      }
      return next;
    });
  }

  function handleAdd() {
    const slugs = Array.from(selected);
    if (!slugs.length) return;
    startSubmit(async () => {
      const result = await batchAssignArticlesAction(slugs, seriesSlug, nextPosition);
      if (result.error) {
        toast.error(result.error);
        return;
      }
      setSelected(new Set());
      setOpen(false);
      toast.success(result.success ?? `Added ${slugs.length} article${slugs.length === 1 ? "" : "s"} to series`);
      router.refresh();
    });
  }

  const allPageSelected = articles.length > 0 && articles.every((a) => selected.has(a.slug));
  const hasFilter = searchInput || tagInput;

  return (
    <>
      <Button size="sm" variant="outline" className="mt-6 w-full sm:w-auto" onClick={handleOpen}>
        <Plus size={14} />
        Add Articles
      </Button>

      <Dialog
        open={open}
        onOpenChange={(v) => {
          if (!v) handleClose();
        }}>
        <DialogContent className="flex max-h-[85vh] flex-col gap-0 p-0 sm:max-w-2xl">
          <DialogHeader className="border-b border-border px-4 py-4 sm:px-6">
            <DialogTitle>Add Articles to Series</DialogTitle>
          </DialogHeader>

          {/* Filters */}
          <div className="flex flex-col gap-2 border-b border-border px-4 py-3 sm:flex-row sm:items-center sm:px-6">
            <div className="relative w-full sm:flex-1">
              <Search size={13} className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" />
              <Input
                placeholder="Search title…"
                value={searchInput}
                onChange={(e) => handleSearchChange(e.target.value)}
                className="h-8 pl-8 text-sm"
              />
            </div>
            <div className="w-full sm:flex-1">
              <Input placeholder="Filter by tag…" value={tagInput} onChange={(e) => handleTagChange(e.target.value)} className="h-8 text-sm" />
            </div>
            {hasFilter && (
              <Button variant="ghost" size="sm" className="h-8 gap-1 px-2 text-muted-foreground" onClick={clearFilters}>
                <X size={12} /> Clear
              </Button>
            )}
            <Button
              variant="ghost"
              size="sm"
              className="h-8 w-8 p-0 text-muted-foreground"
              disabled={fetching}
              onClick={() => load(page, search, tag)}
              title="Refresh">
              <RefreshCw size={13} className={fetching ? "animate-spin" : ""} />
            </Button>
          </div>

          {/* Article list */}
          <div className="flex-1 overflow-y-auto">
            {fetching ? (
              <div className="flex items-center justify-center py-16">
                <Loader2 size={20} className="animate-spin text-muted-foreground" />
              </div>
            ) : articles.length === 0 ? (
              <p className="py-12 text-center text-sm text-muted-foreground">No articles available.</p>
            ) : (
              <ul className="divide-y divide-border">
                {/* Select page row */}
                <li className="flex flex-wrap items-center gap-3 bg-muted/20 px-4 py-2.5 sm:px-6">
                  <Checkbox id="select-page" checked={allPageSelected} onCheckedChange={togglePage} />
                  <label htmlFor="select-page" className="cursor-pointer select-none text-xs text-muted-foreground">
                    {allPageSelected ? "Deselect this page" : `Select this page (${articles.length})`}
                  </label>
                  <span className="w-full font-mono text-[11px] text-muted-foreground sm:ml-auto sm:w-auto">
                    {total} article{total !== 1 ? "s" : ""} found
                  </span>
                </li>

                {articles.map((a) => (
                  <li
                    key={a.slug}
                    className="flex cursor-pointer items-start gap-3 px-4 py-3 hover:bg-muted/30 sm:px-6"
                    onClick={() => toggleArticle(a.slug)}>
                    <Checkbox
                      id={`art-${a.slug}`}
                      checked={selected.has(a.slug)}
                      onCheckedChange={() => toggleArticle(a.slug)}
                      onClick={(e) => e.stopPropagation()}
                      className="mt-0.5 shrink-0"
                    />
                    <div className="min-w-0 flex-1">
                      <p className="text-sm font-medium leading-snug text-foreground">{a.title}</p>
                      <div className="mt-1 flex flex-wrap items-center gap-1.5">
                        {a.date && (
                          <span className="font-mono text-[11px] text-muted-foreground">
                            {new Date(a.date).toLocaleDateString("en-US", { year: "numeric", month: "short", day: "numeric" })}
                          </span>
                        )}
                        {a.tags.map((t) => (
                          <Badge key={t} variant="outline" className="h-4 px-1.5 font-mono text-[10px]">
                            {t}
                          </Badge>
                        ))}
                      </div>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </div>

          {/* Pagination + footer */}
          <div className="flex flex-col gap-3 border-t border-border px-4 py-3 sm:flex-row sm:items-center sm:justify-between sm:px-6">
            <div className="flex items-center gap-1">
              <Button variant="ghost" size="sm" className="h-7 w-7 p-0" disabled={page <= 1 || fetching} onClick={() => load(page - 1, search, tag)}>
                <ChevronLeft size={14} />
              </Button>
              <span className="min-w-16 text-center font-mono text-xs text-muted-foreground">
                {page} / {Math.max(totalPages, 1)}
              </span>
              <Button
                variant="ghost"
                size="sm"
                className="h-7 w-7 p-0"
                disabled={page >= totalPages || fetching}
                onClick={() => load(page + 1, search, tag)}>
                <ChevronRight size={14} />
              </Button>
            </div>

            <DialogFooter className="mx-0 mb-0 w-full flex-col-reverse gap-2 rounded-none border-0 bg-transparent p-0 sm:w-auto sm:flex-row">
              <Button variant="ghost" size="sm" onClick={handleClose} disabled={submitting} className="w-full sm:w-auto">
                Cancel
              </Button>
              <Button size="sm" disabled={selected.size === 0 || submitting} onClick={handleAdd} className="w-full sm:w-auto">
                {submitting ? <Loader2 size={13} className="animate-spin" /> : <Plus size={13} />}
                {submitting ? "Adding…" : `Add ${selected.size > 0 ? selected.size : ""} Article${selected.size !== 1 ? "s" : ""}`}
              </Button>
            </DialogFooter>
          </div>
        </DialogContent>
      </Dialog>
    </>
  );
}
