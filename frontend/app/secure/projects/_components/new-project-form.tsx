"use client";

import { useActionState } from "react";
import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { createProjectAction } from "@/app/actions/projects";
import { Button, buttonVariants } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="space-y-1.5">
      <Label className="text-xs font-medium uppercase tracking-wider text-muted-foreground">{label}</Label>
      {children}
    </div>
  );
}

export function NewProjectForm() {
  const [state, action, pending] = useActionState(createProjectAction, {});
  const currentYear = String(new Date().getFullYear());

  return (
    <section>
      <Link
        href="/secure/projects"
        className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground hover:text-foreground">
        <ArrowLeft size={12} /> Back
      </Link>
      <h2 className="mt-4 text-lg font-medium text-foreground">New project</h2>

      <form action={action} className="mt-6 space-y-5">
        <Field label="Name">
          <Input name="name" required />
        </Field>
        <Field label="Description">
          <Textarea name="description" rows={3} />
        </Field>
        <div className="grid grid-cols-2 gap-4">
          <Field label="URL">
            <Input type="url" name="href" placeholder="https://" />
          </Field>
          <Field label="Year">
            <Input name="year" defaultValue={currentYear} />
          </Field>
        </div>

        {state.error && <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{state.error}</p>}

        <div className="flex gap-2 pt-2">
          <Button type="submit" disabled={pending}>
            {pending ? "Creating…" : "Create project"}
          </Button>
          <Link href="/secure/projects" className={buttonVariants({ variant: "ghost" })}>
            Cancel
          </Link>
        </div>
      </form>
    </section>
  );
}
