"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { logoutAction } from "@/app/actions/auth";
import { Button } from "@/components/ui/button";
import type { User } from "@/lib/api.server";

const tabs = [
  { href: "/secure/articles", label: "Articles" },
  { href: "/secure/projects", label: "Projects" },
  { href: "/secure/series", label: "Series" },
] as const;

export function SecureNav({ user }: { user: User }) {
  const pathname = usePathname();

  return (
    <div className="flex flex-col gap-6">
      <div className="flex items-start justify-between gap-4">
        <div>
          <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Secure</p>
          <h1 className="mt-3 text-3xl font-semibold tracking-tight text-foreground">Manage content</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Signed in as <span className="font-medium text-foreground">{user.username}</span> · <span className="capitalize">{user.role}</span>
          </p>
        </div>

        <form action={logoutAction}>
          <Button type="submit" variant="ghost" size="sm">
            Sign out
          </Button>
        </form>
      </div>

      <nav className="flex gap-1 border-b border-border">
        {tabs.map((t) => {
          const isActive = pathname.startsWith(t.href);
          return (
            <Link
              key={t.href}
              href={t.href}
              className={`-mb-px border-b-2 px-3 py-2 text-sm transition-colors ${
                isActive ? "border-foreground text-foreground" : "border-transparent text-muted-foreground hover:text-foreground"
              }`}>
              {t.label}
            </Link>
          );
        })}
      </nav>
    </div>
  );
}
