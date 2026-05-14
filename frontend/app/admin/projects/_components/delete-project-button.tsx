"use client";

import { useTransition } from "react";
import { Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { deleteProjectAction } from "@/app/actions/projects";

export function DeleteProjectButton({ name }: { name: string }) {
  const [pending, startTransition] = useTransition();

  function handleClick() {
    if (!confirm(`Delete "${name}"?`)) return;
    startTransition(() => deleteProjectAction(name));
  }

  return (
    <Button size="sm" variant="ghost" onClick={handleClick} disabled={pending}>
      <Trash2 size={14} />
    </Button>
  );
}
