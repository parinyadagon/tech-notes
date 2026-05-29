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

export const revalidate = 300;

export default async function SeriesListPage() {
  const seriesList = await getSeriesList().catch(() => []);

  return (
    <SiteShell>
      <div className="mx-auto max-w-3xl px-4 sm:px-6 pt-20 pb-20">
        <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Series</p>
        <h1 className="mt-4 text-h1 font-bold text-foreground">Deep-dives.</h1>
        <p className="mt-4 max-w-xl text-muted-foreground">Multi-part explorations on topics worth covering properly.</p>

        <div className="mt-12">
          {seriesList.length === 0 ? (
            <p className="text-sm text-muted-foreground">No series yet.</p>
          ) : (
            <ul className="grid gap-4 sm:grid-cols-2">
              {seriesList.map((s, i) => {
                const partCount = s.articles?.length ?? 0;
                return (
                  <li key={s.id} className="content-reveal" style={{ animationDelay: `${80 + i * 60}ms` }}>
                    <Link
                      href={`/series/${s.slug}`}
                      className="group relative flex h-full flex-col rounded-xl border border-border/50 bg-card p-6 transition-all duration-200 hover:border-border hover:-translate-y-0.5 hover:shadow-md">
                      <span className="select-none font-mono text-4xl font-bold leading-none tabular-nums text-muted-foreground/50">
                        {String(i + 1).padStart(2, "0")}
                      </span>
                      <div className="mt-4 flex-1">
                        <h2 className="text-[1.0625rem] font-semibold leading-snug text-foreground group-hover:underline underline-offset-4">
                          {s.title}
                        </h2>
                        {s.description && <p className="mt-1.5 line-clamp-2 text-[0.9375rem] text-muted-foreground">{s.description}</p>}
                      </div>
                      <div className="mt-5 flex items-center justify-between">
                        <span className="rounded-full bg-muted px-2.5 py-0.5 font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                          {partCount} {partCount === 1 ? "part" : "parts"}
                        </span>
                        <ArrowRight size={14} className="text-muted-foreground transition-transform group-hover:translate-x-1" />
                      </div>
                    </Link>
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      </div>
    </SiteShell>
  );
}
