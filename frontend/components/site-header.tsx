"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Moon, Sun } from "lucide-react";
import { ThemeToggler } from "@/components/animate-ui/primitives/effects/theme-toggler";
import { useTheme } from "./theme-provider";

const navLinks = [
  { href: "/", label: "Articles" },
  { href: "/series", label: "Series" },
  { href: "/projects", label: "Projects" },
  { href: "/about", label: "About" },
  { href: "/secure", label: "Secure" },
] as const;

export function SiteHeader() {
  const { theme, resolvedTheme, setTheme } = useTheme();
  const pathname = usePathname();

  return (
    <header className="sticky top-0 z-40 border-b border-border bg-background/80 backdrop-blur-md">
      <div className="mx-auto flex h-14 max-w-3xl items-center justify-between px-4 sm:px-6">
        <Link href="/" className="font-mono text-sm font-medium tracking-tight text-foreground transition-opacity hover:opacity-70">
          ~/blog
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
          <ThemeToggler theme={theme} resolvedTheme={resolvedTheme} setTheme={(next) => setTheme(next === "system" ? resolvedTheme : next)}>
            {({ effective, toggleTheme }) => (
              <button
                onClick={() => toggleTheme(effective === "dark" ? "light" : "dark")}
                aria-label={`Switch theme, current theme is ${effective}`}
                title={`Theme: ${effective}`}
                className="ml-1 inline-flex h-8 w-8 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-accent hover:text-foreground">
                {effective === "dark" ? <Moon size={15} /> : <Sun size={15} />}
              </button>
            )}
          </ThemeToggler>
        </nav>
      </div>
    </header>
  );
}
