import Link from "next/link";
import type { Metadata } from "next";
import { ArrowRight } from "lucide-react";
import { SiteShell } from "@/components/site-shell";
import { getSeriesList } from "@/lib/api.server";

export const metadata: Metadata = {
  title: "Series",
  description: "Collections of related articles published in order.",
  alternates: { canonical: "/series" },
  openGraph: {
    title: "Series — Tech Notes",
    description: "Collections of related articles published in order.",
    url: "/series",
    images: [{ url: "/opengraph-image", width: 1200, height: 630, alt: "Series — Tech Notes" }],
  },
  twitter: {
    card: "summary_large_image",
    title: "Series — Tech Notes",
    description: "Collections of related articles published in order.",
    images: ["/opengraph-image"],
  },
};

export const revalidate = 300;

export default async function SeriesListPage() {
  const seriesList = await getSeriesList().catch(() => []);

  return (
    <SiteShell>
      <div className="mx-auto max-w-3xl px-4 sm:px-6 pt-12 pb-16 sm:pt-16 sm:pb-20 lg:pt-20">
        <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Series</p>
        <h1 className="mt-4 text-h1 font-bold text-foreground">Deep-dives.</h1>
        <p className="mt-4 max-w-xl text-muted-foreground">Multi-part explorations on topics worth covering properly.</p>

        <div className="mt-8 sm:mt-10 lg:mt-12">
          {seriesList.length === 0 ? (
            <p className="rounded-md border border-dashed border-border p-8 text-center text-sm text-muted-foreground">No series yet.</p>
          ) : (
            <ul className="grid gap-4 sm:grid-cols-2">
              {seriesList.map((s, i) => {
                const partCount = s.articles?.length ?? 0;
                return (
                  <li key={s.id} className="content-reveal pr-3 pb-3" style={{ animationDelay: `${80 + i * 60}ms` }}>
                    <Link
                      href={`/series/${s.slug}`}
                      className="group relative block h-full rounded-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background">
                      <span
                        aria-hidden="true"
                        className="absolute inset-0 translate-x-1 translate-y-1 rotate-1 rounded-lg border border-border/50 bg-card/70 transition-transform duration-200 ease-out group-hover:translate-x-1.5 group-hover:translate-y-1.5 group-hover:rotate-2 motion-reduce:transition-none motion-reduce:transform-none sm:translate-x-1.5 sm:translate-y-1.5 sm:group-hover:translate-x-2.5 sm:group-hover:translate-y-2.5"
                      />
                      <span
                        aria-hidden="true"
                        className="absolute inset-0 translate-x-2 translate-y-2 rotate-2 rounded-lg border border-border/40 bg-muted/35 transition-transform duration-200 ease-out group-hover:translate-x-2.5 group-hover:translate-y-2.5 group-hover:rotate-3 motion-reduce:transition-none motion-reduce:transform-none sm:translate-x-3 sm:translate-y-3 sm:group-hover:translate-x-4 sm:group-hover:translate-y-4"
                      />
                      <span className="relative z-10 flex h-full flex-col rounded-lg border border-border/60 bg-card p-6 shadow-sm transition-all duration-200 ease-out group-hover:-translate-y-1 group-hover:border-border group-hover:shadow-md motion-reduce:transform-none motion-reduce:transition-none">
                        <span className="select-none font-mono text-4xl font-bold leading-none tabular-nums text-muted-foreground/50">
                          {String(i + 1).padStart(2, "0")}
                        </span>
                        <span className="mt-4 flex-1">
                          <h2 className="text-[1.0625rem] font-semibold leading-snug text-foreground group-hover:underline underline-offset-4">
                            {s.title}
                          </h2>
                          {s.description && <p className="mt-1.5 line-clamp-2 text-[0.9375rem] text-muted-foreground">{s.description}</p>}
                        </span>
                        <span className="mt-5 flex items-center justify-between">
                          <span className="rounded-full bg-muted px-2.5 py-0.5 font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                            {partCount} {partCount === 1 ? "part" : "parts"}
                          </span>
                          <ArrowRight size={14} className="text-muted-foreground transition-transform group-hover:translate-x-1 motion-reduce:transform-none" />
                        </span>
                      </span>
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
