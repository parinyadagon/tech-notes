"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { Tabs, TabsList, TabsTrigger } from "@/components/animate-ui/components/animate/tabs";

const statusTabs = [
  { href: "/secure/articles", label: "All", value: "all" },
  { href: "/secure/articles?status=published", label: "Published", value: "published" },
  { href: "/secure/articles?status=draft", label: "Drafts", value: "draft" },
] as const;

type ArticleStatusTabsProps = {
  status?: string;
};

export function ArticleStatusTabs({ status }: ArticleStatusTabsProps) {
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
              href={tab.href}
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
