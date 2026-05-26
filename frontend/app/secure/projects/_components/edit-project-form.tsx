"use client";

import { useActionState } from "react";
import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { updateProjectAction } from "@/app/actions/projects";
import type { Project } from "@/lib/api.server";
import { Button, buttonVariants } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { DeleteProjectButton } from "./delete-project-button";
import { PublishToggle } from "./publish-toggle";

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="space-y-1.5">
      <Label className="text-xs font-medium uppercase tracking-wider text-muted-foreground">{label}</Label>
      {children}
    </div>
  );
}

export function EditProjectForm({ project }: { project: Project }) {
  const boundAction = updateProjectAction.bind(null, project.name);
  const [state, action, pending] = useActionState(boundAction, {});

  return (
    <section>
      <Link
        href="/secure/projects"
        className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground hover:text-foreground">
        <ArrowLeft size={12} /> Back
      </Link>
      <div className="mt-4 flex items-center justify-between gap-4">
        <div className="flex items-center gap-3">
          <h2 className="text-lg font-medium text-foreground">Edit project</h2>
          <span
            className={`rounded px-1.5 py-0.5 font-mono text-[10px] uppercase tracking-wider ${
              project.status === "published"
                ? "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400"
                : "bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400"
            }`}>
            {project.status ?? "draft"}
          </span>
        </div>
        <div className="flex gap-2">
          <PublishToggle name={project.name} status={project.status ?? "draft"} />
          <DeleteProjectButton name={project.name} />
        </div>
      </div>

      <form action={action} className="mt-6 space-y-5">
        <Field label="Name">
          <Input name="name" defaultValue={project.name} />
        </Field>
        <Field label="Description">
          <Textarea name="description" defaultValue={project.description} rows={3} />
        </Field>
        <div className="grid grid-cols-2 gap-4">
          <Field label="GitHub URL">
            <Input type="url" name="href" defaultValue={project.href ?? ""} />
          </Field>
          <Field label="Year">
            <Input name="year" defaultValue={String(project.year ?? "")} />
          </Field>
        </div>
        <Field label="Demo URL">
          <Input type="url" name="demo_href" defaultValue={project.demo_href ?? ""} placeholder="https://…  (optional)" />
        </Field>

        {state.error && <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{state.error}</p>}

        <div className="flex gap-2 pt-2">
          <Button type="submit" disabled={pending}>
            {pending ? "Saving…" : "Save changes"}
          </Button>
          <Link href="/secure/projects" className={buttonVariants({ variant: "ghost" })}>
            Cancel
          </Link>
        </div>
      </form>
    </section>
  );
}
