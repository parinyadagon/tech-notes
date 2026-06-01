"use client";

import { useActionState } from "react";
import { createSeriesAction } from "@/app/actions/series";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { useErrorToast } from "@/hooks/use-error-toast";

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="space-y-1.5">
      <Label className="text-xs font-medium uppercase tracking-wider text-muted-foreground">{label}</Label>
      {children}
    </div>
  );
}

export function NewSeriesForm() {
  const [state, action, pending] = useActionState(createSeriesAction, {});
  useErrorToast(state.error);

  return (
    <form action={action} className="mt-6 max-w-xl space-y-5">
      <Field label="Title">
        <Input name="title" required autoFocus />
      </Field>
      <Field label="Slug">
        <Input name="slug" required placeholder="e.g. go-hexagonal-arch" />
      </Field>
      <Field label="Description">
        <Textarea name="description" rows={3} placeholder="Optional description…" />
      </Field>
      {state.error && <p className="text-sm text-destructive">{state.error}</p>}
      <Button type="submit" disabled={pending} className="w-full sm:w-auto">
        {pending ? "Creating…" : "Create series"}
      </Button>
    </form>
  );
}
