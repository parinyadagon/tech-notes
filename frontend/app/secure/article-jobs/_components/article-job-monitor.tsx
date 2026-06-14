"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import Link from "next/link";
import { AlertTriangle, ExternalLink, XCircle } from "lucide-react";
import { toast } from "sonner";
import { Button, buttonVariants } from "@/components/ui/button";
import { ArticleReviewScorePendingPanel, ArticleReviewScorecardPanel } from "@/components/article-review-scorecard";
import type { ArticleBriefSummary, ArticleJob, ArticleJobEvent, ArticleReviewScorecard } from "@/lib/api.server";

type DonePayload = {
  status?: string;
  title?: string;
  description?: string;
  tags?: string[];
  keywords?: string[];
  slug_suggestion?: string;
  brief_summary?: ArticleBriefSummary;
  review?: ArticleReviewScorecard;
  error?: string;
};

type ProgressPayload = {
  step?: string;
  label?: string;
  pct?: number;
};

export function ArticleJobMonitor({ initialJob }: { initialJob: ArticleJob }) {
  const [job, setJob] = useState(initialJob);
  const [events, setEvents] = useState<ArticleJobEvent[]>([]);
  const [isCanceling, setIsCanceling] = useState(false);
  const notifiedStatusRef = useRef(initialJob.status);

  useEffect(() => {
    const url = `/api/article-jobs/${encodeURIComponent(initialJob.job_id)}/events`;
    const source = new EventSource(url, { withCredentials: true });
    source.addEventListener("article-job-event", (message) => {
      const event = JSON.parse(message.data) as ArticleJobEvent;
      setEvents((current) => (current.some((item) => item.id === event.id) ? current : [...current, event]));
      if (event.event_type === "progress") {
        const payload = event.payload_json as ProgressPayload;
        setJob((current) => {
          if (current.status === "completed" || current.status === "failed") {
            return current;
          }
          return {
            ...current,
            status: current.status === "pending" ? "running" : current.status,
            current_step: payload.label || payload.step || current.current_step,
            progress_pct: typeof payload.pct === "number" ? payload.pct : current.progress_pct,
          };
        });
      }
      if (event.event_type === "done") {
        void refreshJob(initialJob.job_id).then((next) => {
          if (next) setJob(next);
        });
      }
    });
    return () => source.close();
  }, [initialJob.job_id]);

  useEffect(() => {
    if (job.status === notifiedStatusRef.current) return;
    notifiedStatusRef.current = job.status;

    if (job.status === "completed") {
      toast.success("Draft generated", job.article_slug ? { description: "Open the draft to review and edit it." } : undefined);
    }

    if (job.status === "failed") {
      if (isCanceledJobStatus(job.status, job.error)) {
        toast.success("Generation canceled");
        return;
      }
      toast.error(job.error || "Article generation failed.");
    }
  }, [job.article_slug, job.error, job.status]);

  const lastDone = useMemo(() => {
    const done = [...events].reverse().find((event) => event.event_type === "done");
    return (done?.payload_json ?? {}) as DonePayload;
  }, [events]);
  const slugSuggestion = job.slug_suggestion || lastDone.slug_suggestion || "";
  const briefSummary = job.brief_summary || lastDone.brief_summary;
  const review = job.review || lastDone.review;
  const briefProfile = formatBriefProfile(briefSummary);
  const canceled = isCanceledJobStatus(job.status, job.error);
  const canCancel = job.status === "pending" || job.status === "running";
  const shouldShowPendingScore = !review && (job.status === "completed" || job.status === "failed");

  async function handleCancel() {
    if (!canCancel || isCanceling) return;
    setIsCanceling(true);
    try {
      const next = await cancelJob(job.job_id);
      setJob(next);
    } catch {
      toast.error("Failed to cancel generation.");
    } finally {
      setIsCanceling(false);
    }
  }

  return (
    <div className="space-y-6">
      <div className="space-y-2">
        <div className="flex items-center justify-between gap-4">
          <span className="font-mono text-xs uppercase tracking-wider text-muted-foreground">{job.status}</span>
          <div className="flex items-center gap-2">
            {canCancel && (
              <Button type="button" size="sm" variant="destructive" onClick={handleCancel} disabled={isCanceling}>
                <XCircle size={14} />
                {isCanceling ? "Canceling" : "Cancel"}
              </Button>
            )}
            <span className="font-mono text-xs text-muted-foreground">{job.progress_pct}%</span>
          </div>
        </div>
        <div className="h-2 overflow-hidden rounded bg-muted">
          <div className="h-full bg-foreground transition-all" style={{ width: `${Math.max(0, Math.min(100, job.progress_pct))}%` }} />
        </div>
        {job.current_step && <p className="text-sm text-muted-foreground">{job.current_step}</p>}
      </div>

      {job.status === "failed" && (
        <div className={canceled ? "flex gap-3 rounded-md border border-border bg-muted/60 p-4 text-sm text-muted-foreground" : "flex gap-3 rounded-md border border-destructive/30 bg-destructive/10 p-4 text-sm text-destructive"}>
          {canceled ? <XCircle size={16} className="mt-0.5 shrink-0" /> : <AlertTriangle size={16} className="mt-0.5 shrink-0" />}
          <p>{job.error || lastDone.error || "Article generation failed."}</p>
        </div>
      )}

      {review ? <ArticleReviewScorecardPanel review={review} /> : shouldShowPendingScore ? <ArticleReviewScorePendingPanel /> : null}

      {job.status === "completed" && (
        <div className="rounded-md border border-border p-4">
          <h3 className="text-sm font-medium text-foreground">{lastDone.title || "Generated draft saved"}</h3>
          {lastDone.description && <p className="mt-2 text-sm text-muted-foreground">{lastDone.description}</p>}
          {briefProfile && <p className="mt-3 text-sm text-muted-foreground">Brief: {briefProfile}</p>}
          {briefSummary?.tone && <p className="mt-1 text-sm text-muted-foreground">Tone: {briefSummary.tone}</p>}
          {briefSummary?.mood && <p className="mt-1 text-sm text-muted-foreground">Mood: {briefSummary.mood}</p>}
          {slugSuggestion && (
            <p className="mt-3 break-all font-mono text-xs text-muted-foreground">
              Suggested slug: {slugSuggestion}
            </p>
          )}
          <div className="mt-4 flex flex-col gap-2 sm:flex-row sm:flex-wrap">
            {job.article_slug && (
              <Link href={`/secure/articles/${job.article_slug}`} className={buttonVariants({ size: "sm", variant: "outline", className: "w-full sm:w-auto" })}>
                <ExternalLink size={14} />
                Open draft
              </Link>
            )}
          </div>
        </div>
      )}

      <div>
        <h3 className="text-sm font-medium text-foreground">Timeline</h3>
        {events.length === 0 ? (
          <p className="mt-3 rounded-md border border-dashed border-border p-6 text-center text-sm text-muted-foreground">Waiting for worker events.</p>
        ) : (
          <ol className="mt-3 divide-y divide-border border-y border-border">
            {events.map((event) => {
              const payload = event.payload_json as ProgressPayload & DonePayload;
              return (
                <li key={event.id} className="py-3">
                  <div className="flex flex-col gap-1 sm:flex-row sm:items-center sm:justify-between sm:gap-4">
                    <p className="text-sm font-medium text-foreground">{payload.label || payload.step || payload.status || event.event_type}</p>
                    <span className="font-mono text-[11px] uppercase tracking-wider text-muted-foreground">{event.event_type}</span>
                  </div>
                  {event.error && <p className="mt-1 text-sm text-destructive">{event.error}</p>}
                  <p className="mt-1 break-all font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                    {event.subject} / {new Date(event.created_at).toLocaleString("en-US")}
                  </p>
                </li>
              );
            })}
          </ol>
        )}
      </div>
    </div>
  );
}

async function refreshJob(jobId: string): Promise<ArticleJob | null> {
  const res = await fetch(`/api/article-jobs/${encodeURIComponent(jobId)}`, {
    credentials: "include",
    cache: "no-store",
  });
  if (!res.ok) return null;
  const body = (await res.json()) as { data: ArticleJob };
  return body.data;
}

async function cancelJob(jobId: string): Promise<ArticleJob> {
  const res = await fetch(`/api/article-jobs/${encodeURIComponent(jobId)}/cancel`, {
    method: "POST",
    credentials: "include",
    cache: "no-store",
  });
  if (!res.ok) {
    throw new Error("cancel failed");
  }
  const body = (await res.json()) as { data: ArticleJob };
  return body.data;
}

function formatBriefProfile(summary?: ArticleBriefSummary): string {
  if (!summary) return "";
  return [summary.outline_style, summary.depth, summary.reader_level, summary.content_goal].filter(Boolean).join(" / ");
}

function isCanceledJobStatus(status: ArticleJob["status"], error: string): boolean {
  return status === "failed" && error.trim().toLowerCase() === "article generation canceled";
}
