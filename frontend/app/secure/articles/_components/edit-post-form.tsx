"use client";

import { useActionState } from "react";
import Link from "next/link";
import { ArrowLeft, Eye, Sparkles } from "lucide-react";
import { updateArticleAction } from "@/app/actions/articles";
import { ArticleReviewScorePendingPanel, ArticleReviewScorecardPanel } from "@/components/article-review-scorecard";
import type { Article, ArticleBriefSummary, ArticleJob } from "@/lib/api.server";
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

function BriefSummaryPanel({ job }: { job: ArticleJob }) {
  const summary = job.brief_summary;
  if (!summary) return null;

  const profile = [
    ["Audience", summary.audience],
    ["Reader", summary.reader_level],
    ["Goal", summary.content_goal],
    ["SEO intent", summary.seo_intent],
    ["Depth", summary.depth],
    ["Outline", summary.outline_style],
  ].filter(([, value]) => Boolean(value));
  const specialFormat = formatSpecialFormat(summary);

  return (
    <section className="rounded-md border border-border p-4">
      <div className="flex items-start gap-3">
        <Sparkles size={16} className="mt-0.5 shrink-0 text-muted-foreground" />
        <div className="min-w-0 flex-1">
          <div className="flex flex-col gap-1 sm:flex-row sm:items-center sm:justify-between sm:gap-4">
            <h3 className="text-sm font-medium text-foreground">Generator brief</h3>
            <Link href={`/secure/article-jobs/${job.job_id}`} className="font-mono text-[11px] uppercase tracking-wider text-muted-foreground hover:text-foreground">
              View job
            </Link>
          </div>
          {profile.length > 0 && (
            <dl className="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-2">
              {profile.map(([label, value]) => (
                <div key={label}>
                  <dt className="font-mono text-[10px] uppercase tracking-wider text-muted-foreground">{label}</dt>
                  <dd className="mt-1 text-sm text-foreground">{value}</dd>
                </div>
              ))}
            </dl>
          )}
          {summary.tone && <p className="mt-3 text-sm text-muted-foreground">Tone: {summary.tone}</p>}
          {summary.mood && <p className="mt-1 text-sm text-muted-foreground">Mood: {summary.mood}</p>}
          {specialFormat && <p className="mt-1 text-sm text-muted-foreground">Format: {specialFormat}</p>}
        </div>
      </div>
    </section>
  );
}

function formatSpecialFormat(summary: ArticleBriefSummary): string {
  return summary.special_format?.filter(Boolean).join(", ") ?? "";
}

function defaultEditableSlug(articleSlug: string, suggestion?: string): string {
  const suggestedSlug = suggestion?.trim();
  if (!suggestedSlug) return articleSlug;

  const stillGeneratedSlug = articleSlug === suggestedSlug || articleSlug.startsWith(`${suggestedSlug}-`);
  return stillGeneratedSlug ? suggestedSlug : articleSlug;
}

export function EditArticleForm({ article, generatorJob }: { article: Article; generatorJob?: ArticleJob | null }) {
  const boundAction = updateArticleAction.bind(null, article.slug);
  const [state, action, pending] = useActionState(boundAction, {});
  useErrorToast(state.error);
  const shouldShowPendingScore = generatorJob && !generatorJob.review && (generatorJob.status === "completed" || generatorJob.status === "failed");
  const defaultSlug = defaultEditableSlug(article.slug, generatorJob?.slug_suggestion);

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
          <Input name="slug" defaultValue={defaultSlug} required />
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
        {generatorJob?.review ? <ArticleReviewScorecardPanel review={generatorJob.review} /> : shouldShowPendingScore ? <ArticleReviewScorePendingPanel /> : null}
        {generatorJob?.brief_summary && <BriefSummaryPanel job={generatorJob} />}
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
