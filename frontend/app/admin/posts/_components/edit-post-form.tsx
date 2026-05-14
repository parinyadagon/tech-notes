"use client";

import { useActionState } from "react";
import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { updatePostAction } from "@/app/actions/posts";
import type { Post } from "@/lib/api.server";
import { Button, buttonVariants } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { DeletePostButton } from "./delete-post-button";
import { PublishToggle } from "./publish-toggle";

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="space-y-1.5">
      <Label className="text-xs font-medium uppercase tracking-wider text-muted-foreground">{label}</Label>
      {children}
    </div>
  );
}

export function EditPostForm({ post }: { post: Post }) {
  const boundAction = updatePostAction.bind(null, post.slug);
  const [state, action, pending] = useActionState(boundAction, {});

  return (
    <section>
      <Link
        href="/admin/posts"
        className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground hover:text-foreground">
        <ArrowLeft size={12} /> Back
      </Link>
      <div className="mt-4 flex items-center justify-between gap-4">
        <div className="flex items-center gap-3">
          <h2 className="text-lg font-medium text-foreground">Edit post</h2>
          <span
            className={`rounded px-1.5 py-0.5 font-mono text-[10px] uppercase tracking-wider ${
              post.status === "published"
                ? "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400"
                : "bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400"
            }`}>
            {post.status}
          </span>
        </div>
        <div className="flex gap-2">
          <PublishToggle slug={post.slug} status={post.status} />
          <DeletePostButton slug={post.slug} title={post.title} />
        </div>
      </div>

      <form action={action} className="mt-6 space-y-5">
        <Field label="Title">
          <Input name="title" defaultValue={post.title} required />
        </Field>
        <Field label="Slug">
          <Input value={post.slug} disabled />
        </Field>
        <Field label="Description">
          <Input name="description" defaultValue={post.description} />
        </Field>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <Field label="Date">
            <Input type="date" name="date" defaultValue={post.date?.slice(0, 10)} required />
          </Field>
          <Field label="Reading time">
            <Input name="reading_time" defaultValue={post.reading_time} />
          </Field>
        </div>
        <Field label="Tags (comma-separated)">
          <Input name="tags" defaultValue={post.tags?.map((t) => t.name).join(", ") ?? ""} />
        </Field>
        <Field label="Content (markdown)">
          <Textarea name="content" defaultValue={post.content} rows={18} className="font-mono text-sm" />
        </Field>

        {state.error && <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">{state.error}</p>}

        <div className="flex gap-2 pt-2">
          <Button type="submit" disabled={pending}>
            {pending ? "Saving…" : "Save changes"}
          </Button>
          <Link href="/admin/posts" className={buttonVariants({ variant: "ghost" })}>
            Cancel
          </Link>
        </div>
      </form>
    </section>
  );
}
