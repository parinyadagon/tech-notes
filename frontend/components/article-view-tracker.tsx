"use client";

import { useEffect } from "react";

type Props = {
  slug: string;
};

export function ArticleViewTracker({ slug }: Props) {
  useEffect(() => {
    const controller = new AbortController();
    void fetch(`/api/articles/${encodeURIComponent(slug)}/views`, {
      method: "POST",
      signal: controller.signal,
    }).catch(() => {
      // Reading should never fail because analytics did.
    });

    return () => controller.abort();
  }, [slug]);

  return null;
}
