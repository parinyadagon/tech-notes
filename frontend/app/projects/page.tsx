import type { Metadata } from "next";
import { ArrowUpRight } from "lucide-react";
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
    images: [{ url: "/og", width: 1200, height: 630, alt: "Projects — Tech Notes" }],
  },
  twitter: {
    card: "summary_large_image",
    title: "Projects — Tech Notes",
    description: "Things I've built — projects spanning high-performance systems, developer tools, and AI.",
  },
};

const PAGE_SIZE = 5;

export default async function ProjectsPage({ searchParams }: { searchParams: Promise<{ page?: string }> }) {
  const { page: pageParam } = await searchParams;
  const page = Math.max(1, Number(pageParam ?? "1") || 1);

  const { data: projectsRaw, total } = await getProjects(page, PAGE_SIZE);
  const projects = projectsRaw ?? [];
  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE));

  return (
    <SiteShell>
      <div className="mx-auto max-w-3xl px-4 sm:px-6 pt-20">
        <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Projects</p>
        <h1 className="mt-4 text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">Things I&apos;ve built.</h1>
        <p className="mt-4 max-w-xl text-muted-foreground">A small, selective list. Each one solved a real problem I had.</p>

        <ul className="mt-12 divide-y divide-border border-t border-border">
          {projects.map((p) => (
            <li key={p.id}>
              <a href={p.href} target="_blank" rel="noreferrer" className="group flex items-baseline gap-4 py-6">
                <span className="w-16 shrink-0 font-mono text-xs uppercase tracking-wider text-muted-foreground">{p.year}</span>
                <div className="min-w-0 flex-1">
                  <h2 className="flex items-center gap-1.5 font-mono text-base font-medium text-foreground transition-colors group-hover:text-muted-foreground">
                    {p.name}
                    <ArrowUpRight size={14} className="opacity-0 transition-opacity group-hover:opacity-100" />
                  </h2>
                  <p className="mt-1 text-sm text-muted-foreground">{p.description}</p>
                </div>
              </a>
            </li>
          ))}
        </ul>

        <Pagination currentPage={page} totalPages={totalPages} to="/projects" />
      </div>
    </SiteShell>
  );
}
