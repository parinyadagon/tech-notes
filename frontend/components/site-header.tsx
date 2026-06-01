"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { AnimatedThemeToggler } from "@/components/ui/animated-theme-toggler";

const navLinks = [
  { href: "/", label: "Articles" },
  { href: "/series", label: "Series" },
  { href: "/projects", label: "Projects" },
  { href: "/about", label: "About" },
] as const;

export function SiteHeader() {
  const pathname = usePathname();

  return (
    <header className="sticky top-0 z-40 border-b border-border bg-background/80 backdrop-blur-md">
      <div className="mx-auto flex h-14 max-w-3xl items-center justify-between px-4 sm:px-6">
        <Link
          href="/"
          aria-label="Tech Notes by Parinya"
          className="flex min-w-0 flex-col font-mono text-sm font-medium leading-none tracking-tight text-foreground transition-opacity hover:opacity-70">
          <span>Tech Notes</span>
          <span className="mt-1 hidden text-[10px] font-normal uppercase tracking-wider text-muted-foreground sm:block">by Parinya</span>
        </Link>

        <nav className="flex items-center gap-0 sm:gap-1">
          {navLinks.map((l) => {
            const isActive = l.href === "/" ? pathname === "/" : pathname.startsWith(l.href);
            return (
              <Link
                key={l.href}
                href={l.href}
                className={`rounded-md px-2 py-1.5 font-mono text-xs sm:px-3 sm:text-sm transition-colors hover:text-foreground ${
                  isActive ? "text-foreground" : "text-muted-foreground"
                }`}>
                {l.label}
              </Link>
            );
          })}
          <AnimatedThemeToggler
            variant="circle"
            duration={700}
            aria-label="Switch theme"
            title="Switch theme"
            className="ml-1 inline-flex h-8 w-8 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-accent hover:text-foreground [&_svg]:size-[15px]"
          />
        </nav>
      </div>
    </header>
  );
}
