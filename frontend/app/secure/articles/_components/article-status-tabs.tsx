"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { Tabs, TabsList, TabsTrigger } from "@/components/animate-ui/components/animate/tabs";

const statusTabs = [
  { label: "All", value: "all" },
  { label: "Published", value: "published" },
  { label: "Drafts", value: "draft" },
] as const;

type ArticleStatusTabsProps = {
  status?: string;
  search?: string;
};

function getHref(status: string, search?: string) {
  const params = new URLSearchParams();
  if (status === "published" || status === "draft") params.set("status", status);
  if (search) params.set("search", search);
  const qs = params.toString();
  return qs ? `/secure/articles?${qs}` : "/secure/articles";
}

export function ArticleStatusTabs({ status, search }: ArticleStatusTabsProps) {
  const routeActiveStatus = status === "published" || status === "draft" ? status : "all";
  const [activeStatus, setActiveStatus] = useState(routeActiveStatus);

  useEffect(() => {
    const frame = requestAnimationFrame(() => setActiveStatus(routeActiveStatus));
    return () => cancelAnimationFrame(frame);
  }, [routeActiveStatus]);

  return (
    <Tabs value={activeStatus} onValueChange={setActiveStatus} className="mb-4">
      <TabsList>
        {statusTabs.map((tab) => (
          <TabsTrigger key={tab.value} value={tab.value} asChild>
            <Link
              href={getHref(tab.value, search)}
              data-no-transition="true"
              onClick={() => setActiveStatus(tab.value)}
              className="min-w-24">
              {tab.label}
            </Link>
          </TabsTrigger>
        ))}
      </TabsList>
    </Tabs>
  );
}
