"use client";

import { useState, useTransition } from "react";
import { assignArticleAction } from "@/app/actions/series";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

type SeriesOption = {
  slug: string;
  title: string;
};

type Props = {
  articleSlug: string;
  currentSeriesSlug: string | null;
  currentPosition: number | null;
  seriesList: SeriesOption[];
};

export function SeriesSelector({ articleSlug, currentSeriesSlug, currentPosition, seriesList }: Props) {
  const [seriesSlug, setSeriesSlug] = useState(currentSeriesSlug ?? "");
  const [position, setPosition] = useState(currentPosition ?? "");
  const [pending, startTransition] = useTransition();
  const [saved, setSaved] = useState(false);

  function handleSave() {
    setSaved(false);
    startTransition(async () => {
      await assignArticleAction(articleSlug, seriesSlug || null, seriesSlug && position ? Number(position) : undefined);
      setSaved(true);
    });
  }

  const dirty = seriesSlug !== (currentSeriesSlug ?? "") || Number(position) !== (currentPosition ?? "");

  return (
    <div className="space-y-3">
      <div className="flex items-center gap-2">
        <Select
          value={seriesSlug || null}
          onValueChange={(val) => {
            setSeriesSlug(val ?? "");
            setSaved(false);
          }}>
          <SelectTrigger className="h-9 flex-1 text-sm">
            <SelectValue placeholder="— None —" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="">— None —</SelectItem>
            {seriesList.map((s) => (
              <SelectItem key={s.slug} value={s.slug}>
                {s.title}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        {seriesSlug && (
          <input
            type="number"
            min={1}
            value={position}
            onChange={(e) => {
              setPosition(e.target.value);
              setSaved(false);
            }}
            placeholder="Part #"
            className="w-20 rounded-md border border-border bg-background px-3 py-2 text-sm text-foreground focus:outline-none focus:ring-2 focus:ring-ring"
          />
        )}

        <button
          type="button"
          disabled={pending || !dirty}
          onClick={handleSave}
          className="rounded-md border border-border px-3 py-2 text-xs font-medium text-foreground transition-colors hover:bg-accent disabled:opacity-40">
          {pending ? "Saving…" : "Apply"}
        </button>
      </div>

      {saved && <p className="text-xs text-green-600 dark:text-green-400">Series assignment saved.</p>}
    </div>
  );
}
