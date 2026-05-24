"use client";

import { useState, useTransition } from "react";
import { Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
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
    startTransition(() => void assignArticleAction(selected, seriesSlug, nextPosition));
    setSelected("");
  }

  if (available.length === 0) return null;

  return (
    <div className="mt-6 flex items-center gap-2">
      <Select value={selected} onValueChange={(v) => setSelected(v ?? "")}>
        <SelectTrigger className="flex-1">
          <SelectValue placeholder="Select an article to add" />
        </SelectTrigger>
        <SelectContent>
          {available.map((a) => (
            <SelectItem key={a.slug} value={a.slug}>
              {a.title}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      <Button size="sm" disabled={!selected || pending} onClick={handleAdd}>
        <Plus size={14} />
        {pending ? "Adding…" : "Add"}
      </Button>
    </div>
  );
}
