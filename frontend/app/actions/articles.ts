"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { createArticle, updateArticle, deleteArticle, ApiError } from "@/lib/api.server";
import { slugify } from "@/lib/storage";
import { setActionToast } from "@/lib/action-toast.server";
import { publicActionError } from "./action-error";

export type ActionState = { error?: string };

function parseCommaSeparatedList(value: FormDataEntryValue | null): string[] {
  return String(value ?? "")
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean);
}

// ---------------------------------------------------------------------------
// Create
// ---------------------------------------------------------------------------

export async function createArticleAction(_prev: ActionState, formData: FormData): Promise<ActionState> {
  const title = String(formData.get("title") ?? "").trim();
  const slugInput = String(formData.get("slug") ?? "").trim();
  const slug = slugInput || slugify(title);

  if (!slug || !title) return { error: "Title and slug are required." };

  try {
    await createArticle({
      slug,
      title,
      description: String(formData.get("description") ?? ""),
      seo_keywords: parseCommaSeparatedList(formData.get("seo_keywords")),
      content: String(formData.get("content") ?? ""),
      reading_time: String(formData.get("reading_time") ?? "5 min read"),
      date: String(formData.get("date") ?? new Date().toISOString().slice(0, 10)),
      tags: parseCommaSeparatedList(formData.get("tags")),
      status: (formData.get("status") as "draft" | "published") || "draft",
    });
  } catch (err) {
    if (err instanceof ApiError && err.status === 409) {
      return { error: `Slug "${slug}" already exists.` };
    }
    return { error: publicActionError(err, "Failed to create article.") };
  }

  revalidatePath("/secure/articles");
  revalidatePath("/");
  await setActionToast({
    type: "success",
    message: "Article created",
    description: `"${title}" is ready in the article list.`,
  });
  redirect("/secure/articles");
}

// ---------------------------------------------------------------------------
// Update
// ---------------------------------------------------------------------------

export async function updateArticleAction(slug: string, _prev: ActionState, formData: FormData): Promise<ActionState> {
  const title = String(formData.get("title") ?? "").trim();
  const nextSlug = String(formData.get("slug") ?? "").trim();

  if (!slug || !nextSlug || !title) return { error: "Title and slug are required." };

  let updatedSlug = nextSlug;
  try {
    const article = await updateArticle(slug, {
      slug: nextSlug,
      title,
      description: String(formData.get("description") ?? ""),
      seo_keywords: parseCommaSeparatedList(formData.get("seo_keywords")),
      content: String(formData.get("content") ?? ""),
      reading_time: String(formData.get("reading_time") ?? ""),
      date: String(formData.get("date") ?? ""),
      tags: parseCommaSeparatedList(formData.get("tags")),
      status: (formData.get("status") as "draft" | "published") || undefined,
    });
    updatedSlug = article.slug;
  } catch (err) {
    if (err instanceof ApiError && err.status === 409) {
      return { error: `Slug "${nextSlug}" already exists.` };
    }
    return { error: publicActionError(err, "Failed to update article.") };
  }

  revalidatePath("/secure/articles");
  revalidatePath("/");
  revalidatePath(`/articles/${slug}`);
  revalidatePath(`/secure/articles/${slug}`);
  if (updatedSlug !== slug) {
    revalidatePath(`/articles/${updatedSlug}`);
    revalidatePath(`/secure/articles/${updatedSlug}`);
  }
  await setActionToast({
    type: "success",
    message: "Article updated",
    description: "Your changes were saved.",
  });
  redirect("/secure/articles");
}

// ---------------------------------------------------------------------------
// Delete
// ---------------------------------------------------------------------------

export async function deleteArticleAction(slug: string): Promise<void> {
  let failed = false;
  try {
    await deleteArticle(slug);
  } catch {
    failed = true;
    // ignore — redirect anyway
  }
  revalidatePath("/secure/articles");
  revalidatePath("/");
  revalidatePath(`/articles/${slug}`);
  await setActionToast(
    failed
      ? { type: "error", message: "Article delete failed", description: "The list was refreshed, but the article may still exist." }
      : { type: "success", message: "Article deleted" },
  );
  redirect("/secure/articles");
}

// ---------------------------------------------------------------------------
// Publish / Unpublish
// ---------------------------------------------------------------------------

export async function publishArticleAction(slug: string): Promise<void> {
  await updateArticle(slug, { status: "published" });
  revalidatePath("/secure/articles");
  revalidatePath("/");
  revalidatePath(`/articles/${slug}`);
}

export async function unpublishArticleAction(slug: string): Promise<void> {
  await updateArticle(slug, { status: "draft" });
  revalidatePath("/secure/articles");
  revalidatePath("/");
  revalidatePath(`/articles/${slug}`);
}
