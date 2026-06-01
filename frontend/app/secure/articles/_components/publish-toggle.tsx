"use client";

import { useTransition } from "react";
import { Globe, EyeOff } from "lucide-react";
import { toast } from "sonner";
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
      try {
        if (status === "published") {
          await unpublishArticleAction(slug);
          toast.success("Article unpublished");
        } else {
          await publishArticleAction(slug);
          toast.success("Article published");
        }
      } catch {
        toast.error(status === "published" ? "Failed to unpublish article" : "Failed to publish article");
      }
    });
  }

  if (status === "published") {
    return (
      <Button type="button" variant="outline" size="sm" onClick={handleToggle} disabled={isPending} className="flex-1 sm:flex-none">
        <EyeOff size={14} />
        {isPending ? "Unpublishing…" : "Unpublish"}
      </Button>
    );
  }

  return (
    <Button type="button" size="sm" onClick={handleToggle} disabled={isPending} className="flex-1 sm:flex-none">
      <Globe size={14} />
      {isPending ? "Publishing…" : "Publish"}
    </Button>
  );
}
