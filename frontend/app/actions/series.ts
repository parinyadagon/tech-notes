"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import {
  createSeries,
  updateSeries,
  deleteSeries,
  assignArticleToSeries,
  batchAssignArticlesToSeries,
  getSecureArticles,
  ApiError,
} from "@/lib/api.server";
import { setActionToast } from "@/lib/action-toast.server";
import { publicActionError } from "./action-error";

export type ActionState = { error?: string; success?: string };

export async function createSeriesAction(_prev: ActionState, formData: FormData): Promise<ActionState> {
  const title = String(formData.get("title") ?? "").trim();
  const slug = String(formData.get("slug") ?? "").trim();
  const description = String(formData.get("description") ?? "").trim();

  if (!slug || !title) return { error: "Title and slug are required." };

  try {
    await createSeries({ slug, title, description });
  } catch (err) {
    if (err instanceof ApiError && err.status === 409) {
      return { error: `Slug "${slug}" already exists.` };
    }
    return { error: publicActionError(err, "Failed to create series.") };
  }

  revalidatePath("/secure/series");
  revalidatePath("/series");
  await setActionToast({
    type: "success",
    message: "Series created",
    description: `"${title}" is ready to manage.`,
  });
  redirect("/secure/series");
}

export async function updateSeriesAction(slug: string, _prev: ActionState, formData: FormData): Promise<ActionState> {
  const title = String(formData.get("title") ?? "").trim();
  const description = String(formData.get("description") ?? "").trim();

  if (!title) return { error: "Title is required." };

  try {
    await updateSeries(slug, { title, description });
  } catch (err) {
    return { error: publicActionError(err, "Failed to update series.") };
  }

  revalidatePath("/secure/series");
  revalidatePath("/series");
  revalidatePath(`/series/${slug}`);
  return { success: "Series updated" };
}

export async function deleteSeriesAction(slug: string): Promise<ActionState> {
  try {
    await deleteSeries(slug);
  } catch (err) {
    return { error: publicActionError(err, "Failed to delete series.") };
  }
  revalidatePath("/secure/series");
  revalidatePath("/series");
  revalidatePath(`/series/${slug}`);
  return { success: "Series deleted" };
}

export async function assignArticleAction(
  articleSlug: string,
  seriesSlug: string | null,
  position?: number,
  currentSeriesSlug?: string,
): Promise<ActionState> {
  try {
    await assignArticleToSeries(articleSlug, { series_slug: seriesSlug, position });
  } catch (err) {
    return { error: publicActionError(err, "Failed to assign article.") };
  }
  const slugToRevalidate = seriesSlug ?? currentSeriesSlug;
  revalidatePath("/secure/series");
  revalidatePath(`/secure/articles/${articleSlug}`);
  revalidatePath("/series");
  if (slugToRevalidate) {
    revalidatePath(`/secure/series/${slugToRevalidate}`);
    revalidatePath(`/series/${slugToRevalidate}`);
  }
  return { success: seriesSlug ? "Article added to series" : "Article removed from series" };
}

export async function batchAssignArticlesAction(articleSlugs: string[], seriesSlug: string, startPosition: number): Promise<ActionState> {
  try {
    await batchAssignArticlesToSeries(
      seriesSlug,
      articleSlugs.map((slug, i) => ({ slug, position: startPosition + i })),
    );
  } catch (err) {
    return { error: publicActionError(err, "Failed to assign articles.") };
  }
  revalidatePath("/secure/series");
  revalidatePath("/series");
  revalidatePath(`/secure/series/${seriesSlug}`);
  revalidatePath(`/series/${seriesSlug}`);
  return { success: "Articles added to series" };
}

export type ArticlePickerItem = {
  slug: string;
  title: string;
  tags: string[];
  date: string;
};

export type FetchAvailableArticlesResult = {
  articles: ArticlePickerItem[];
  total: number;
  page: number;
  limit: number;
};

export async function fetchAvailableArticlesAction(params: {
  excludeSlugs: string[];
  page: number;
  limit: number;
  search?: string;
  tag?: string;
}): Promise<FetchAvailableArticlesResult> {
  const { excludeSlugs, page, limit, search, tag } = params;
  const excludeSet = new Set(excludeSlugs);
  const res = await getSecureArticles(page, limit, tag, undefined, search);
  const articles = (res.data ?? [])
    .filter((a) => !excludeSet.has(a.slug))
    .map((a) => ({
      slug: a.slug,
      title: a.title,
      tags: (a.tags ?? []).map((t) => t.name),
      date: a.date ?? a.created_at ?? "",
    }));
  return { articles, total: res.total, page: res.page, limit: res.limit };
}
