"use client";

import { useTransition } from "react";
import { Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { deletePostAction } from "@/app/actions/posts";

export function DeletePostButton({ slug, title }: { slug: string; title: string }) {
  const [pending, startTransition] = useTransition();

  function handleClick() {
    if (!confirm(`Delete "${title}"?`)) return;
    startTransition(() => deletePostAction(slug));
  }

  return (
    <Button size="sm" variant="ghost" onClick={handleClick} disabled={pending}>
      <Trash2 size={14} />
    </Button>
  );
}
