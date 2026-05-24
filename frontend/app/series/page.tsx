import Link from "next/link";
import type { Metadata } from "next";
import { ArrowRight } from "lucide-react";
import { SiteShell } from "@/components/site-shell";
import { getSeriesList } from "@/lib/api.server";

export const metadata: Metadata = {
  title: "Series",
  description: "Collections of related articles published in order.",
  alternates: { canonical: "/series" },
};

export default async function SeriesListPage() {
  let seriesList = await getSeriesList().catch(() => []);

  return (
    <SiteShell>
      <section className="mx-auto max-w-3xl px-4 sm:px-6 pt-12 pb-16">
        <header className="mb-10">
          <h1 className="text-2xl font-semibold tracking-tight text-foreground">Series</h1>
          <p className="mt-2 text-sm text-muted-foreground">Collections of related articles published in order.</p>
        </header>

        {seriesList.length === 0 ? (
          <p className="text-sm text-muted-foreground">No series yet.</p>
        ) : (
          <ul className="divide-y divide-border border-y border-border">
            {seriesList.map((s) => (
              <li key={s.id}>
                <Link
                  href={`/series/${s.slug}`}
                  className="group flex items-center justify-between gap-4 py-5 transition-colors hover:bg-accent/30 -mx-4 px-4 sm:-mx-6 sm:px-6">
                  <div className="min-w-0 flex-1">
                    <p className="font-medium text-foreground group-hover:underline underline-offset-4">{s.title}</p>
                    {s.description && <p className="mt-0.5 truncate text-sm text-muted-foreground">{s.description}</p>}
                  </div>
                  <div className="flex items-center gap-3 shrink-0">
                    <span className="font-mono text-xs text-muted-foreground">{s.articles?.length ?? 0} parts</span>
                    <ArrowRight size={14} className="text-muted-foreground" />
                  </div>
                </Link>
              </li>
            ))}
          </ul>
        )}
      </section>
    </SiteShell>
  );
}
