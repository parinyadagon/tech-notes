"use client";

import { useActionState, useRef } from "react";
import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { slugify } from "@/lib/storage";
import { createArticleAction } from "@/app/actions/articles";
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

export function NewArticleForm() {
  const [state, action, pending] = useActionState(createArticleAction, {});
  const today = new Date().toISOString().slice(0, 10);
  const statusRef = useRef<HTMLInputElement>(null);

  function handleTitleBlur(e: React.FocusEvent<HTMLInputElement>) {
    const slugInput = e.currentTarget.form?.elements.namedItem("slug") as HTMLInputElement | null;
    if (slugInput && !slugInput.value && e.target.value) {
      slugInput.value = slugify(e.target.value);
    }
  }

  return (
    <section>
      <Link
        href="/secure/articles"
        className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground hover:text-foreground">
        <ArrowLeft size={12} /> Back
      </Link>
      <h2 className="mt-4 text-lg font-medium text-foreground">New article</h2>

      <form action={action} className="mt-6 space-y-5">
        <input type="hidden" name="status" ref={statusRef} defaultValue="draft" />
        <Field label="Title">
          <Input name="title" onBlur={handleTitleBlur} required />
        </Field>
        <Field label="Slug">
          <Input name="slug" placeholder="auto-from-title" />
        </Field>
        <Field label="Description">
          <Input name="description" />
        </Field>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <Field label="Date">
            <Input type="date" name="date" defaultValue={today} required />
          </Field>
          <Field label="Reading time">
            <Input name="reading_time" defaultValue="5 min read" />
          </Field>
        </div>
        <Field label="Tags (comma-separated)">
          <Input name="tags" placeholder="systems, performance" />
        </Field>
        <Field label="SEO keywords (comma-separated)">
          <Input name="seo_keywords" placeholder="golang best practices, backend development" />
        </Field>
        <Field label="Content (markdown)">
          <Textarea name="content" rows={18} className="font-mono text-sm" />
        </Field>

        {state.error && <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{state.error}</p>}

        <div className="flex gap-2 pt-2">
          <Button
            type="submit"
            variant="outline"
            disabled={pending}
            onClick={() => {
              if (statusRef.current) statusRef.current.value = "draft";
            }}>
            {pending ? "Saving…" : "Save as draft"}
          </Button>
          <Button
            type="submit"
            disabled={pending}
            onClick={() => {
              if (statusRef.current) statusRef.current.value = "published";
            }}>
            {pending ? "Publishing…" : "Publish"}
          </Button>
          <Link href="/secure/articles" className={buttonVariants({ variant: "ghost" })}>
            Cancel
          </Link>
        </div>
      </form>
    </section>
  );
}
