import Link from "next/link";
import { redirect } from "next/navigation";
import { Clock, FileText } from "lucide-react";
import { buttonVariants } from "@/components/ui/button";
import { ArticleSearchForm } from "@/components/article-search-form";
import { Pagination } from "@/components/pagination";
import { getArticleJobs } from "@/lib/api.server";
import { NewArticleJobForm } from "./_components/new-article-job-form";

const PAGE_SIZE = 10;

function statusClass(status: string) {
  if (status === "completed") return "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400";
  if (status === "failed") return "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400";
  if (status === "running") return "bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400";
  return "bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400";
}

function scoreClass(status?: string) {
  if (status === "approved") return "border-green-200 text-green-700 dark:border-green-900/70 dark:text-green-400";
  if (status) return "border-amber-200 text-amber-700 dark:border-amber-900/70 dark:text-amber-400";
  return "border-border text-muted-foreground";
}

export default async function ArticleJobsPage({ searchParams }: { searchParams: Promise<{ page?: string; status?: string; search?: string }> }) {
  const { page: pageParam, status, search: searchParam } = await searchParams;
  const page = Math.max(1, Number(pageParam ?? "1") || 1);
  const search = searchParam?.trim() || undefined;
  const { data: jobsRaw, total } = await getArticleJobs(page, PAGE_SIZE, status, search);
  const jobs = jobsRaw ?? [];
  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE));
  if (total > 0 && page > totalPages) {
    const params = new URLSearchParams();
    if (totalPages > 1) params.set("page", String(totalPages));
    if (status) params.set("status", status);
    if (search) params.set("search", search);
    const qs = params.toString();
    redirect(qs ? `/secure/article-jobs?${qs}` : "/secure/article-jobs");
  }
  const firstItem = total === 0 ? 0 : (page - 1) * PAGE_SIZE + 1;
  const lastItem = Math.min(total, page * PAGE_SIZE);

  return (
    <section>
      <div className="mb-6">
        <h2 className="text-lg font-medium text-foreground">Article generator</h2>
        <p className="mt-1 text-sm text-muted-foreground">Create draft articles through the external worker contract.</p>
      </div>

      <NewArticleJobForm />

      <div className="mt-8">
        <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
          <div>
            <h3 className="text-sm font-medium text-foreground">Jobs</h3>
            <p className="mt-1 text-sm text-muted-foreground">
              {total === 0 ? (search ? `No jobs matched "${search}".` : "No generator jobs yet.") : `Showing ${firstItem}-${lastItem} of ${total} jobs`}
            </p>
          </div>
          <ArticleSearchForm action="/secure/article-jobs" status={status} search={search} compact placeholder="Search jobs" />
        </div>
        {jobs.length === 0 ? (
          <p className="mt-4 rounded-md border border-dashed border-border p-8 text-center text-sm text-muted-foreground">
            {search ? "No jobs matched your search." : "No generator jobs yet."}
          </p>
        ) : (
          <ul className="mt-4 divide-y divide-border border-y border-border">
            {jobs.map((job) => (
              <li key={job.job_id} className="flex flex-col gap-3 py-4 sm:flex-row sm:items-center sm:justify-between sm:gap-4">
                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <p className="min-w-0 basis-full text-sm font-medium text-foreground sm:basis-auto sm:truncate">{job.topic}</p>
                    <span className={`shrink-0 rounded px-1.5 py-0.5 font-mono text-[10px] uppercase tracking-wider ${statusClass(job.status)}`}>
                      {job.status}
                    </span>
                    {(job.review || job.status === "completed" || job.status === "failed") && (
                      <span className={`shrink-0 rounded border px-1.5 py-0.5 font-mono text-[10px] uppercase tracking-wider ${scoreClass(job.review?.status)}`}>
                        {job.review ? `Score ${job.review.overall_score}/100` : "Score pending"}
                      </span>
                    )}
                  </div>
                  <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                    <span>{job.language}</span>
                    <span>{job.progress_pct}%</span>
                    <span className="inline-flex items-center gap-1">
                      <Clock size={11} />
                      {new Date(job.created_at).toLocaleString("en-US")}
                    </span>
                    {job.current_step && <span>{job.current_step}</span>}
                  </div>
                </div>
                <Link href={`/secure/article-jobs/${job.job_id}`} className={buttonVariants({ size: "sm", variant: "outline", className: "w-full sm:w-auto" })}>
                  <FileText size={14} /> Detail
                </Link>
              </li>
            ))}
          </ul>
        )}
        <Pagination currentPage={page} totalPages={totalPages} to="/secure/article-jobs" query={{ status, search }} />
      </div>
    </section>
  );
}
