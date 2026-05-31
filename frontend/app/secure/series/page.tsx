import Link from "next/link";
import { Plus } from "lucide-react";
import { buttonVariants } from "@/components/ui/button";
import { getSecureSeriesList } from "@/lib/api.server";
import { DeleteSeriesButton } from "./_components/delete-series-button";

export default async function SecureSeriesPage() {
  const seriesList = await getSecureSeriesList().catch(() => []);

  return (
    <section>
      <div className="mb-6 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <h2 className="text-lg font-medium text-foreground">Series</h2>
        <Link href="/secure/series/new" className={buttonVariants({ size: "sm", className: "w-full leading-none sm:w-auto" })}>
          <Plus className="size-3.5 translate-y-px" />
          <span>New series</span>
        </Link>
      </div>

      {seriesList.length === 0 ? (
        <p className="rounded-md border border-dashed border-border p-8 text-center text-sm text-muted-foreground">
          No series yet. Create one to get started.
        </p>
      ) : (
        <ul className="divide-y divide-border border-y border-border">
          {seriesList.map((s) => (
            <li key={s.id} className="flex flex-col gap-3 py-4 sm:flex-row sm:items-center sm:justify-between sm:gap-4">
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-medium text-foreground">{s.title}</p>
                {s.description && <p className="mt-0.5 truncate text-xs text-muted-foreground">{s.description}</p>}
              </div>
              <div className="flex w-full shrink-0 flex-wrap items-center gap-2 sm:w-auto sm:gap-3">
                <span className="font-mono text-xs text-muted-foreground">{s.articles?.length ?? 0} parts</span>
                <Link href={`/secure/series/${s.slug}`} className={buttonVariants({ variant: "outline", size: "sm", className: "flex-1 sm:flex-none" })}>
                  Manage
                </Link>
                <DeleteSeriesButton slug={s.slug} title={s.title} />
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
