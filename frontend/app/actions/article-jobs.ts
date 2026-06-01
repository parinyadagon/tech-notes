"use server";

import { redirect } from "next/navigation";
import { createArticleJob, ApiError } from "@/lib/api.server";
import { setActionToast } from "@/lib/action-toast.server";
import { publicActionError } from "./action-error";

export type ArticleJobActionState = { error?: string };

export async function createArticleJobAction(_prev: ArticleJobActionState, formData: FormData): Promise<ArticleJobActionState> {
  let jobId: string;
  try {
    const job = await createArticleJob({
      topic: String(formData.get("topic") ?? "").trim(),
      category: String(formData.get("category") ?? "tech").trim(),
      language: String(formData.get("language") ?? "en").trim(),
      instructions: String(formData.get("instructions") ?? "").trim(),
    });
    jobId = job.job_id;
  } catch (err) {
    if (err instanceof ApiError && err.status === 503) {
      return { error: "Article generator is disabled or unavailable." };
    }
    return { error: publicActionError(err, "Failed to create article generation job.") };
  }
  await setActionToast({
    type: "success",
    message: "Generation started",
    description: "The worker timeline will update as events arrive.",
  });
  redirect(`/secure/article-jobs/${jobId}`);
}
