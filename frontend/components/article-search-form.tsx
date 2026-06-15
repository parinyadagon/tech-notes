"use client";

import { useRouter } from "next/navigation";
import { Search, X } from "lucide-react";
import { type FormEvent, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

type ArticleSearchFormProps = {
  action: "/" | "/secure/articles" | "/secure/article-jobs";
  search?: string;
  status?: string;
  compact?: boolean;
  placeholder?: string;
};

export function ArticleSearchForm({ action, search, status, compact = false, placeholder = "Search articles" }: ArticleSearchFormProps) {
  const router = useRouter();
  const [value, setValue] = useState(search ?? "");
  const trimmed = value.trim();

  const clearHref = status ? `${action}?status=${encodeURIComponent(status)}` : action;

  function getSearchHref(nextSearch: string) {
    const params = new URLSearchParams();
    if (status) params.set("status", status);
    if (nextSearch) params.set("search", nextSearch);
    const qs = params.toString();
    return qs ? `${action}?${qs}` : action;
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    router.push(getSearchHref(trimmed));
  }

  return (
    <form
      action={action}
      onSubmit={handleSubmit}
      className={
        compact
          ? "flex w-full min-w-0 flex-col gap-2 sm:flex-row lg:max-w-md"
          : "flex w-full min-w-0 flex-col gap-2 sm:max-w-md sm:flex-row"
      }>
      {status && <Input type="hidden" name="status" value={status} />}
      <div className="relative min-w-0 flex-1">
        <Search size={14} className="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-muted-foreground" />
        <Input
          type="search"
          name="search"
          value={value}
          onChange={(event) => setValue(event.target.value)}
          placeholder={placeholder}
          className="pl-8"
        />
      </div>
      <div className="flex w-full items-center gap-2 sm:w-auto">
        <Button type="submit" size="sm" className="min-w-0 flex-1 sm:min-w-20 sm:flex-none" disabled={!trimmed}>
          Search
        </Button>
        {search && (
          <Button
            type="button"
            size="sm"
            variant="ghost"
            aria-label="Clear search"
            className="min-w-0 flex-1 sm:flex-none"
            onClick={() => router.push(clearHref)}
            data-no-transition="true">
            <X size={14} /> Clear
          </Button>
        )}
      </div>
    </form>
  );
}
