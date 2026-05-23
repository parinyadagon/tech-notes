"use client";

import { useTransition } from "react";
import { Globe, EyeOff } from "lucide-react";
import { Button } from "@/components/ui/button";
import { publishArticleAction, unpublishArticleAction } from "@/app/actions/articles";

interface PublishToggleProps {
  slug: string;
  status: "draft" | "published";
}

export function PublishToggle({ slug, status }: PublishToggleProps) {
  const [isPending, startTransition] = useTransition();

  function handleToggle() {
    startTransition(async () => {
      if (status === "published") {
        await unpublishArticleAction(slug);
      } else {
        await publishArticleAction(slug);
      }
    });
  }

  if (status === "published") {
    return (
      <Button type="button" variant="outline" size="sm" onClick={handleToggle} disabled={isPending}>
        <EyeOff size={14} />
        {isPending ? "Unpublishing…" : "Unpublish"}
      </Button>
    );
  }

  return (
    <Button type="button" size="sm" onClick={handleToggle} disabled={isPending}>
      <Globe size={14} />
      {isPending ? "Publishing…" : "Publish"}
    </Button>
  );
}
