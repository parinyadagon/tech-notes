"use client";

import { useTransition } from "react";
import { Globe, EyeOff } from "lucide-react";
import { Button } from "@/components/ui/button";
import { publishProjectAction, unpublishProjectAction } from "@/app/actions/projects";

interface PublishToggleProps {
  name: string;
  status: string;
}

export function PublishToggle({ name, status }: PublishToggleProps) {
  const [isPending, startTransition] = useTransition();

  function handleToggle() {
    startTransition(async () => {
      if (status === "published") {
        await unpublishProjectAction(name);
      } else {
        await publishProjectAction(name);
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
