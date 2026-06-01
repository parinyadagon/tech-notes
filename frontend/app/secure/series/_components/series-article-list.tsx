"use client";

import { useState, useTransition } from "react";
import { useRouter } from "next/navigation";
import { DndContext, closestCenter, KeyboardSensor, PointerSensor, useSensor, useSensors, DragEndEvent } from "@dnd-kit/core";
import { arrayMove, SortableContext, sortableKeyboardCoordinates, useSortable, verticalListSortingStrategy } from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import { GripVertical, X } from "lucide-react";
import { toast } from "sonner";
import { assignArticleAction } from "@/app/actions/series";

type ArticleItem = {
  id: number;
  slug: string;
  title: string;
};

function SortableItem({ article, index, onRemove }: { article: ArticleItem; index: number; onRemove: (slug: string) => void }) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
    id: article.id,
  });

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
    opacity: isDragging ? 0.5 : 1,
  };

  return (
    <li ref={setNodeRef} style={style} className="flex items-center gap-3 rounded-md border border-border bg-background px-3 py-3 sm:px-4">
      <button
        {...attributes}
        {...listeners}
        suppressHydrationWarning
        className="cursor-grab text-muted-foreground hover:text-foreground active:cursor-grabbing"
        aria-label="Drag to reorder">
        <GripVertical size={16} />
      </button>
      <span className="w-5 shrink-0 font-mono text-xs text-muted-foreground">{index + 1}</span>
      <span className="min-w-0 flex-1 truncate text-sm text-foreground">{article.title}</span>
      <button
        onClick={() => onRemove(article.slug)}
        className="text-muted-foreground hover:text-destructive transition-colors"
        aria-label={`Remove ${article.title} from series`}>
        <X size={14} />
      </button>
    </li>
  );
}

export function SeriesArticleList({ initialArticles, seriesSlug }: { initialArticles: ArticleItem[]; seriesSlug: string }) {
  const router = useRouter();
  const [articles, setArticles] = useState(initialArticles);
  const [, startTransition] = useTransition();

  const sensors = useSensors(useSensor(PointerSensor), useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }));

  function handleDragEnd(event: DragEndEvent) {
    const { active, over } = event;
    if (!over || active.id === over.id) return;

    const oldIndex = articles.findIndex((a) => a.id === active.id);
    const newIndex = articles.findIndex((a) => a.id === over.id);
    const reordered = arrayMove(articles, oldIndex, newIndex);
    setArticles(reordered);

    // Persist each position change
    startTransition(async () => {
      const results = await Promise.all(reordered.map((article, i) => assignArticleAction(article.slug, seriesSlug, i + 1)));
      const error = results.find((result) => result.error)?.error;
      if (error) {
        toast.error(error);
        router.refresh();
        return;
      }
      toast.success("Series order saved");
    });
  }

  function handleRemove(slug: string) {
    setArticles((prev) => prev.filter((a) => a.slug !== slug));
    startTransition(async () => {
      const result = await assignArticleAction(slug, null, undefined, seriesSlug);
      if (result.error) {
        toast.error(result.error);
        router.refresh();
        return;
      }
      toast.success(result.success ?? "Article removed from series");
      router.refresh();
    });
  }

  if (articles.length === 0) {
    return (
      <p className="rounded-md border border-dashed border-border p-6 text-center text-sm text-muted-foreground">
        No articles in this series yet. Add one below.
      </p>
    );
  }

  return (
    <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={handleDragEnd}>
      <SortableContext items={articles.map((a) => a.id)} strategy={verticalListSortingStrategy}>
        <ul className="space-y-2">
          {articles.map((article, i) => (
            <SortableItem key={article.id} article={article} index={i} onRemove={handleRemove} />
          ))}
        </ul>
      </SortableContext>
    </DndContext>
  );
}
