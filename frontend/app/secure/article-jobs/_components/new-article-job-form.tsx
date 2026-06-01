"use client";

import { useActionState } from "react";
import { Sparkles } from "lucide-react";
import { createArticleJobAction } from "@/app/actions/article-jobs";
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

export function NewArticleJobForm() {
  const [state, action, pending] = useActionState(createArticleJobAction, {});
  useErrorToast(state.error);

  return (
    <form action={action} className="space-y-4 border-y border-border py-5">
      <Field label="Topic">
        <Input name="topic" required placeholder="Building decoupled workers with JetStream" />
      </Field>
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <Field label="Category">
          <Input name="category" defaultValue="tech" required />
        </Field>
        <Field label="Language">
          <Input name="language" defaultValue="en" required />
        </Field>
      </div>
      <Field label="Instructions">
        <Textarea name="instructions" rows={4} placeholder="Tone, angle, outline constraints, sources to avoid..." />
      </Field>
      {state.error && <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{state.error}</p>}
      <Button type="submit" disabled={pending} className="w-full sm:w-auto">
        <Sparkles size={14} />
        {pending ? "Starting..." : "Generate draft"}
      </Button>
    </form>
  );
}
