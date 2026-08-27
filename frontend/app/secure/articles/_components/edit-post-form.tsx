"use client";

import { useActionState } from "react";
import Link from "next/link";
import { ArrowLeft, Eye } from "lucide-react";
import { updateArticleAction } from "@/app/actions/articles";
import type { Article } from "@/lib/api.server";
import { Button, buttonVariants } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { useErrorToast } from "@/hooks/use-error-toast";
import { DeleteArticleButton } from "./delete-post-button";
import { PublishToggle } from "./publish-toggle";

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="space-y-1.5">
      <Label className="text-xs font-medium uppercase tracking-wider text-muted-foreground">{label}</Label>
      {children}
    </div>
  );
}

export function EditArticleForm({ article }: { article: Article }) {
  const boundAction = updateArticleAction.bind(null, article.slug);
  const [state, action, pending] = useActionState(boundAction, {});
  useErrorToast(state.error);

  return (
    <section>
      <Link
        href="/secure/articles"
        className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground hover:text-foreground">
        <ArrowLeft size={12} /> Back
      </Link>
      <div className="mt-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between sm:gap-4">
        <div className="flex flex-wrap items-center gap-3">
          <h2 className="text-lg font-medium text-foreground">Edit article</h2>
          <span
            className={`rounded px-1.5 py-0.5 font-mono text-[10px] uppercase tracking-wider ${
              article.status === "published"
                ? "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400"
                : "bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400"
            }`}>
            {article.status}
          </span>
        </div>
        <div className="flex w-full flex-wrap gap-2 sm:w-auto">
          <Link href={`/articles/${article.slug}/preview`} className={buttonVariants({ variant: "outline", size: "sm", className: "flex-1 sm:flex-none" })}>
            <Eye size={14} />
            Preview
          </Link>
          <PublishToggle slug={article.slug} status={article.status} />
          <DeleteArticleButton slug={article.slug} title={article.title} />
        </div>
      </div>

      <form action={action} className="mt-6 space-y-5">
        <Field label="Title">
          <Input name="title" defaultValue={article.title} required />
        </Field>
        <Field label="Slug">
          <Input name="slug" defaultValue={article.slug} required />
        </Field>
        <Field label="Description">
          <Input name="description" defaultValue={article.description} />
        </Field>
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <Field label="Date">
            <Input type="date" name="date" defaultValue={article.date?.slice(0, 10)} required />
          </Field>
          <Field label="Reading time">
            <Input name="reading_time" defaultValue={article.reading_time} />
          </Field>
        </div>
        <Field label="Tags (comma-separated)">
          <Input name="tags" defaultValue={article.tags?.map((t) => t.name).join(", ") ?? ""} />
        </Field>
        <Field label="SEO keywords (comma-separated)">
          <Input name="seo_keywords" defaultValue={article.seo_keywords?.join(", ") ?? ""} />
        </Field>
        <Field label="Content (markdown)">
          <Textarea name="content" defaultValue={article.content} rows={18} className="font-mono text-sm" />
        </Field>

        {state.error && <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{state.error}</p>}

        <div className="flex flex-col gap-2 pt-2 sm:flex-row">
          <Button type="submit" disabled={pending} className="w-full sm:w-auto">
            {pending ? "Saving…" : "Save changes"}
          </Button>
          <Link href="/secure/articles" className={buttonVariants({ variant: "ghost", className: "w-full sm:w-auto" })}>
            Cancel
          </Link>
        </div>
      </form>
    </section>
  );
}
