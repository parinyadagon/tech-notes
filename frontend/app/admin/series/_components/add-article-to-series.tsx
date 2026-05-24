"use client";

import { useState, useTransition } from "react";
import { Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { assignArticleAction } from "@/app/actions/series";

type ArticleOption = {
  slug: string;
  title: string;
};

export function AddArticleToSeries({
  seriesSlug,
  available,
  nextPosition,
}: {
  seriesSlug: string;
  available: ArticleOption[];
  nextPosition: number;
}) {
  const [selected, setSelected] = useState("");
  const [pending, startTransition] = useTransition();

  function handleAdd() {
    if (!selected) return;
    startTransition(() => assignArticleAction(selected, seriesSlug, nextPosition));
    setSelected("");
  }

  if (available.length === 0) return null;

  return (
    <div className="mt-6 flex items-center gap-2">
      <select
        value={selected}
        onChange={(e) => setSelected(e.target.value)}
        className="flex-1 rounded-md border border-border bg-background px-3 py-2 text-sm text-foreground focus:outline-none focus:ring-2 focus:ring-ring">
        <option value="">— Select an article to add —</option>
        {available.map((a) => (
          <option key={a.slug} value={a.slug}>
            {a.title}
          </option>
        ))}
      </select>
      <Button size="sm" disabled={!selected || pending} onClick={handleAdd}>
        <Plus size={14} />
        {pending ? "Adding…" : "Add"}
      </Button>
    </div>
  );
}
