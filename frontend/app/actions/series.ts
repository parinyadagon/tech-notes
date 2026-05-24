"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { createSeries, updateSeries, deleteSeries, assignArticleToSeries, getAdminArticles, ApiError } from "@/lib/api.server";

export type ActionState = { error?: string };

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
    return { error: err instanceof ApiError ? err.message : "Failed to create series." };
  }

  revalidatePath("/admin/series");
  revalidatePath("/series");
  redirect("/admin/series");
}

export async function updateSeriesAction(slug: string, _prev: ActionState, formData: FormData): Promise<ActionState> {
  const title = String(formData.get("title") ?? "").trim();
  const description = String(formData.get("description") ?? "").trim();

  if (!title) return { error: "Title is required." };

  try {
    await updateSeries(slug, { title, description });
  } catch (err) {
    return { error: err instanceof ApiError ? err.message : "Failed to update series." };
  }

  revalidatePath("/admin/series");
  revalidatePath("/series");
  revalidatePath(`/series/${slug}`);
  return {};
}

export async function deleteSeriesAction(slug: string): Promise<ActionState> {
  try {
    await deleteSeries(slug);
  } catch (err) {
    return { error: err instanceof ApiError ? err.message : "Failed to delete series." };
  }
  revalidatePath("/admin/series");
  revalidatePath("/series");
  return {};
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
    return { error: err instanceof ApiError ? err.message : "Failed to assign article." };
  }
  const slugToRevalidate = seriesSlug ?? currentSeriesSlug;
  revalidatePath("/admin/series");
  revalidatePath(`/admin/articles/${articleSlug}`);
  revalidatePath("/series");
  if (slugToRevalidate) {
    revalidatePath(`/admin/series/${slugToRevalidate}`);
    revalidatePath(`/series/${slugToRevalidate}`);
  }
  return {};
}

export async function batchAssignArticlesAction(articleSlugs: string[], seriesSlug: string, startPosition: number): Promise<ActionState> {
  for (let i = 0; i < articleSlugs.length; i++) {
    try {
      await assignArticleToSeries(articleSlugs[i], {
        series_slug: seriesSlug,
        position: startPosition + i,
      });
    } catch (err) {
      return { error: err instanceof ApiError ? err.message : `Failed to assign article "${articleSlugs[i]}".` };
    }
  }
  revalidatePath("/admin/series");
  revalidatePath("/series");
  revalidatePath(`/admin/series/${seriesSlug}`);
  revalidatePath(`/series/${seriesSlug}`);
  return {};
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
  const res = await getAdminArticles(page, limit, tag, undefined, search);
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
