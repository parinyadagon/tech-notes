import Link from "next/link";
import { Pencil, Plus } from "lucide-react";
import { buttonVariants } from "@/components/ui/button";
import { getSecureProjects } from "@/lib/api.server";
import { DeleteProjectButton } from "./_components/delete-project-button";

export default async function SecureProjectsPage() {
  const { data: projectsRaw } = await getSecureProjects(1, 200);
  const projects = projectsRaw ?? [];

  return (
    <section>
      <div className="mb-6 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <h2 className="text-lg font-medium text-foreground">Projects</h2>
        <Link href="/secure/projects/new" className={buttonVariants({ size: "sm", className: "w-full leading-none sm:w-auto" })}>
          <Plus className="size-3.5 translate-y-px" />
          <span>New project</span>
        </Link>
      </div>
      {projects.length === 0 ? (
        <p className="rounded-md border border-dashed border-border p-8 text-center text-sm text-muted-foreground">No projects yet.</p>
      ) : (
        <ul className="divide-y divide-border border-y border-border">
          {projects.map((p) => (
            <li key={p.id} className="flex flex-col gap-3 py-4 sm:flex-row sm:items-center sm:justify-between sm:gap-4">
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                  <p className="min-w-0 basis-full font-mono text-sm font-medium text-foreground sm:basis-auto sm:truncate">{p.name}</p>
                  <span
                    className={`shrink-0 rounded-full px-2 py-0.5 font-mono text-[10px] uppercase tracking-wider ${
                      p.status === "published"
                        ? "bg-green-500/10 text-green-600 ring-1 ring-green-500/20"
                        : "bg-muted text-muted-foreground ring-1 ring-border"
                    }`}>
                    {p.status}
                  </span>
                </div>
                <p className="mt-1 truncate text-xs text-muted-foreground">
                  {p.year} · {p.description}
                </p>
              </div>
              <div className="flex w-full shrink-0 gap-2 sm:w-auto">
                <Link href={"/secure/projects/" + p.slug} className={buttonVariants({ size: "sm", variant: "outline", className: "flex-1 sm:flex-none" })}>
                  <Pencil size={14} /> Edit
                </Link>
                <DeleteProjectButton slug={p.slug} name={p.name} />
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
