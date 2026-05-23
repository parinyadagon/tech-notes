"use client";

import { useTransition } from "react";
import { Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { deleteArticleAction } from "@/app/actions/articles";

export function DeleteArticleButton({ slug, title }: { slug: string; title: string }) {
  const [pending, startTransition] = useTransition();

  function handleClick() {
    if (!confirm(`Delete "${title}"?`)) return;
    startTransition(() => deleteArticleAction(slug));
  }

  return (
    <Button size="sm" variant="ghost" onClick={handleClick} disabled={pending}>
      <Trash2 size={14} />
    </Button>
  );
}
