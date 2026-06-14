import { AlertTriangle, CheckCircle2, ShieldCheck } from "lucide-react";
import type { ArticleReviewScorecard } from "@/lib/api.server";

const SCORE_LABELS: Record<string, string> = {
  brief_alignment: "Brief",
  factual_grounding: "Facts",
  coverage_depth: "Depth",
  readability_flow: "Readability",
  structure: "Structure",
  seo_readiness: "SEO",
};

export function ArticleReviewScorecardPanel({ review }: { review?: ArticleReviewScorecard | null }) {
  if (!review) return null;

  const scores = Object.entries(SCORE_LABELS).map(([key, label]) => ({
    key,
    label,
    value: review.scores?.[key],
  }));
  const hasWarnings = review.blocking_reasons?.length > 0 || review.verification_flags?.length > 0;

  return (
    <section className="rounded-md border border-border p-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div className="flex items-start gap-3">
          {review.status === "approved" ? (
            <ShieldCheck size={16} className="mt-0.5 shrink-0 text-green-600 dark:text-green-400" />
          ) : (
            <AlertTriangle size={16} className="mt-0.5 shrink-0 text-amber-600 dark:text-amber-400" />
          )}
          <div>
            <h3 className="text-sm font-medium text-foreground">Review scorecard</h3>
            <p className="mt-1 text-sm text-muted-foreground">
              {review.status === "approved" ? "AI quality gate passed. Review the draft before publishing." : "AI quality gate found issues to review."}
            </p>
          </div>
        </div>
        <div className="font-mono text-2xl font-semibold tabular-nums text-foreground">{review.overall_score}/100</div>
      </div>

      <dl className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-3">
        {scores.map(({ key, label, value }) => (
          <div key={key} className="min-w-0">
            <dt className="font-mono text-[10px] uppercase tracking-wider text-muted-foreground">{label}</dt>
            <dd className="mt-1 text-sm font-medium tabular-nums text-foreground">{typeof value === "number" ? `${value}/5` : "n/a"}</dd>
          </div>
        ))}
      </dl>

      {review.revision_actions?.length > 0 && (
        <div className="mt-4 border-t border-border pt-4">
          <h4 className="text-xs font-medium uppercase tracking-wider text-muted-foreground">Revision actions</h4>
          <ul className="mt-2 space-y-2">
            {review.revision_actions.slice(0, 4).map((item, index) => (
              <li key={`${item.category}-${index}`} className="flex gap-2 text-sm text-muted-foreground">
                <CheckCircle2 size={14} className="mt-0.5 shrink-0 text-muted-foreground" />
                <span>
                  <span className="font-medium text-foreground">{item.priority}</span> / {item.action}
                </span>
              </li>
            ))}
          </ul>
        </div>
      )}

      {hasWarnings && (
        <div className="mt-4 border-t border-border pt-4">
          <h4 className="text-xs font-medium uppercase tracking-wider text-muted-foreground">Warnings</h4>
          <ul className="mt-2 space-y-1.5 text-sm text-muted-foreground">
            {review.blocking_reasons?.map((item) => <li key={`block-${item}`}>{item}</li>)}
            {review.verification_flags?.map((item) => <li key={`verify-${item}`}>Verify: {item}</li>)}
          </ul>
        </div>
      )}
    </section>
  );
}

export function ArticleReviewScorePendingPanel() {
  return (
    <section className="rounded-md border border-dashed border-border p-4">
      <div className="flex items-start gap-3">
        <AlertTriangle size={16} className="mt-0.5 shrink-0 text-muted-foreground" />
        <div>
          <h3 className="text-sm font-medium text-foreground">Review scorecard</h3>
          <p className="mt-1 text-sm text-muted-foreground">Score pending. Generate a new draft after the reviewer worker deploy is active.</p>
        </div>
      </div>
    </section>
  );
}
