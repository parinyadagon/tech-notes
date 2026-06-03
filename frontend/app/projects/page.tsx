import type { Metadata } from "next";
import Link from "next/link";
import { ArrowUpRight, GitFork } from "lucide-react";
import { SiteShell } from "@/components/site-shell";
import { Pagination } from "@/components/pagination";
import { getProjects } from "@/lib/api.server";

export const metadata: Metadata = {
  title: "Projects",
  description: "Things I've built — projects spanning high-performance systems, developer tools, and AI.",
  alternates: { canonical: "/projects" },
  openGraph: {
    title: "Projects — Tech Notes",
    description: "Things I've built — projects spanning high-performance systems, developer tools, and AI.",
    url: "/projects",
    images: [{ url: "/opengraph-image", width: 1200, height: 630, alt: "Projects — Tech Notes" }],
  },
  twitter: {
    card: "summary_large_image",
    title: "Projects — Tech Notes",
    description: "Things I've built — projects spanning high-performance systems, developer tools, and AI.",
    images: ["/opengraph-image"],
  },
};

const PAGE_SIZE = 5;

export const revalidate = 300;

export default async function ProjectsPage({ searchParams }: { searchParams: Promise<{ page?: string }> }) {
  const { page: pageParam } = await searchParams;
  const page = Math.max(1, Number(pageParam ?? "1") || 1);

  const { data: projectsRaw, total } = await getProjects(page, PAGE_SIZE);
  const projects = projectsRaw ?? [];
  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE));

  return (
    <SiteShell>
      <div className="mx-auto max-w-3xl px-4 sm:px-6">
        <section className="pt-12 pb-12 sm:pt-16 sm:pb-14 lg:pt-20 lg:pb-16">
          <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Projects</p>
          <h1 className="mt-4 text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">Things I&apos;ve built.</h1>
          <p className="mt-4 max-w-xl text-muted-foreground">A small, selective list. Each one solved a real problem I had.</p>
        </section>

        <section className="border-t border-border pt-8">
          <h2 className="sr-only">Projects</h2>
          {projects.length === 0 ? (
            <p className="rounded-md border border-dashed border-border p-8 text-center text-sm text-muted-foreground">
              No projects yet.
            </p>
          ) : (
            <ul className="space-y-3">
              {projects.map((p, index) => (
                <li key={p.id} className="content-reveal" style={{ animationDelay: `${80 + index * 60}ms` }}>
                  <div className="group relative rounded-lg border border-border/50 bg-card p-5 transition-all duration-200 hover:-translate-y-0.5 hover:border-border hover:shadow-md focus-within:border-border focus-within:shadow-md">
                    <Link
                      aria-label={`View ${p.name}`}
                      className="absolute inset-0 rounded-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
                      href={`/projects/${p.slug}`}
                    />
                    <h2 className="text-base font-medium leading-snug text-foreground">{p.name}</h2>
                    {p.description && <p className="mt-1.5 line-clamp-2 text-sm text-muted-foreground">{p.description}</p>}
                    <div className="pointer-events-none relative z-10 mt-3 flex items-center gap-3">
                      <span className="font-mono text-[11px] uppercase tracking-wider text-muted-foreground">{p.year}</span>
                      {p.href && (
                        <a
                          href={p.href}
                          target="_blank"
                          rel="noreferrer"
                          className="pointer-events-auto inline-flex items-center gap-1 font-mono text-[11px] uppercase tracking-wider text-muted-foreground transition-colors hover:text-foreground">
                          <GitFork size={11} /> Source
                        </a>
                      )}
                      {p.demo_href && (
                        <a
                          href={p.demo_href}
                          target="_blank"
                          rel="noreferrer"
                          className="pointer-events-auto inline-flex items-center gap-1 font-mono text-[11px] uppercase tracking-wider text-primary transition-colors hover:text-primary/80">
                          Demo <ArrowUpRight size={11} />
                        </a>
                      )}
                    </div>
                  </div>
                </li>
              ))}
            </ul>
          )}

          <Pagination currentPage={page} totalPages={totalPages} to="/projects" />
        </section>
      </div>
    </SiteShell>
  );
}
