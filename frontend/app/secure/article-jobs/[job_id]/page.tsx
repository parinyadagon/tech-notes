import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { getArticleJob } from "@/lib/api.server";
import { ArticleJobMonitor } from "../_components/article-job-monitor";

export default async function ArticleJobDetailPage({ params }: { params: Promise<{ job_id: string }> }) {
  const { job_id: jobId } = await params;
  const job = await getArticleJob(jobId);

  return (
    <section>
      <Link
        href="/secure/article-jobs"
        className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground hover:text-foreground">
        <ArrowLeft size={12} /> Back
      </Link>
      <div className="mt-4">
        <p className="font-mono text-xs uppercase tracking-wider text-muted-foreground">{job.language} / {job.category}</p>
        <h2 className="mt-2 text-lg font-medium text-foreground">{job.topic}</h2>
        <p className="mt-1 break-all font-mono text-[11px] uppercase tracking-wider text-muted-foreground">{job.job_id}</p>
      </div>
      <div className="mt-6">
        <ArticleJobMonitor initialJob={job} />
      </div>
    </section>
  );
}
