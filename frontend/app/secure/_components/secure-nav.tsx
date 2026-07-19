"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import { logoutAction } from "@/app/actions/auth";
import { Tabs, TabsList, TabsTrigger } from "@/components/animate-ui/components/animate/tabs";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import type { User } from "@/lib/api.server";

const secureTabs = [
  { href: "/secure/articles", label: "Articles", value: "articles", adminOnly: false },
  { href: "/secure/article-jobs", label: "Generator", value: "generator", adminOnly: false },
  { href: "/secure/projects", label: "Projects", value: "projects", adminOnly: false },
  { href: "/secure/series", label: "Series", value: "series", adminOnly: false },
  { href: "/secure/users", label: "Users", value: "users", adminOnly: true },
  { href: "/secure/ai-configuration", label: "AI Config", value: "ai-config", adminOnly: true },
] as const;

type SecureTabValue = (typeof secureTabs)[number]["value"];
type SecureTab = (typeof secureTabs)[number];

function isSecureTabValue(value: string, tabs: readonly SecureTab[]): value is SecureTabValue {
  return tabs.some((tab) => tab.value === value);
}

export function SecureNav({ user }: { user: User }) {
  const pathname = usePathname();
  const tabs = useMemo(() => secureTabs.filter((tab) => !tab.adminOnly || user.role === "admin"), [user.role]);
  const routeActiveTab = useMemo(() => tabs.find((tab) => pathname.startsWith(tab.href))?.value ?? "articles", [pathname, tabs]);
  const [activeTab, setActiveTab] = useState(routeActiveTab);

  useEffect(() => {
    const frame = requestAnimationFrame(() => setActiveTab(routeActiveTab));
    return () => cancelAnimationFrame(frame);
  }, [routeActiveTab]);

  const handleValueChange = (value: string) => {
    if (isSecureTabValue(value, tabs)) setActiveTab(value);
  };

  return (
    <div className="flex flex-col gap-6">
      <div className="flex items-start justify-between gap-4">
        <div className="min-w-0">
          <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Secure</p>
          <h1 className="mt-3 text-2xl font-semibold tracking-tight text-foreground sm:text-3xl">Manage content</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Signed in as <span className="font-medium text-foreground">{user.username}</span> · <span className="capitalize">{user.role}</span>
          </p>
        </div>

        <AlertDialog>
          <AlertDialogTrigger render={<Button type="button" variant="outline" size="sm" className="shrink-0" />}>
            Sign out
          </AlertDialogTrigger>
          <AlertDialogContent>
            <AlertDialogHeader>
              <AlertDialogTitle>Sign out?</AlertDialogTitle>
              <AlertDialogDescription>
                You will leave the management area and need to sign in again before editing content.
              </AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
              <AlertDialogCancel>Cancel</AlertDialogCancel>
              <form action={logoutAction}>
                <AlertDialogAction type="submit" variant="destructive" className="w-full sm:w-auto">
                  Sign out
                </AlertDialogAction>
              </form>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      </div>

      <Tabs
        value={activeTab}
        onValueChange={handleValueChange}
        className="-mx-4 overflow-x-auto px-4 [-ms-overflow-style:none] [scrollbar-width:none] sm:mx-0 sm:overflow-visible sm:px-0 [&::-webkit-scrollbar]:hidden">
        <TabsList className="min-w-max">
          {tabs.map((tab) => (
            <TabsTrigger key={tab.href} value={tab.value} asChild>
              <Link
                href={tab.href}
                data-no-transition="true"
                onClick={() => setActiveTab(tab.value)}
                className="min-w-20 px-3">
                {tab.label}
              </Link>
            </TabsTrigger>
          ))}
        </TabsList>
      </Tabs>
    </div>
  );
}
