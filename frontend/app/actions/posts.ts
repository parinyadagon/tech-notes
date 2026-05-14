"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { createPost, updatePost, deletePost, ApiError } from "@/lib/api.server";
import { slugify } from "@/lib/storage";

export type ActionState = { error?: string };

// ---------------------------------------------------------------------------
// Create
// ---------------------------------------------------------------------------

export async function createPostAction(_prev: ActionState, formData: FormData): Promise<ActionState> {
  const title = String(formData.get("title") ?? "").trim();
  const slugInput = String(formData.get("slug") ?? "").trim();
  const slug = slugInput || slugify(title);

  if (!slug || !title) return { error: "Title and slug are required." };

  try {
    await createPost({
      slug,
      title,
      description: String(formData.get("description") ?? ""),
      content: String(formData.get("content") ?? ""),
      reading_time: String(formData.get("reading_time") ?? "5 min read"),
      date: String(formData.get("date") ?? new Date().toISOString().slice(0, 10)),
      tags: String(formData.get("tags") ?? "")
        .split(",")
        .map((t) => t.trim())
        .filter(Boolean),
      status: (formData.get("status") as "draft" | "published") || "draft",
    });
  } catch (err) {
    if (err instanceof ApiError && err.status === 409) {
      return { error: `Slug "${slug}" already exists.` };
    }
    return { error: err instanceof ApiError ? err.message : "Failed to create post." };
  }

  revalidatePath("/admin/posts");
  revalidatePath("/");
  redirect("/admin/posts");
}

// ---------------------------------------------------------------------------
// Update
// ---------------------------------------------------------------------------

export async function updatePostAction(slug: string, _prev: ActionState, formData: FormData): Promise<ActionState> {
  try {
    await updatePost(slug, {
      title: String(formData.get("title") ?? ""),
      description: String(formData.get("description") ?? ""),
      content: String(formData.get("content") ?? ""),
      reading_time: String(formData.get("reading_time") ?? ""),
      date: String(formData.get("date") ?? ""),
      tags: String(formData.get("tags") ?? "")
        .split(",")
        .map((t) => t.trim())
        .filter(Boolean),
      status: (formData.get("status") as "draft" | "published") || undefined,
    });
  } catch (err) {
    return { error: err instanceof ApiError ? err.message : "Failed to update post." };
  }

  revalidatePath("/admin/posts");
  revalidatePath("/");
  revalidatePath(`/posts/${slug}`);
  redirect("/admin/posts");
}

// ---------------------------------------------------------------------------
// Delete
// ---------------------------------------------------------------------------

export async function deletePostAction(slug: string): Promise<void> {
  try {
    await deletePost(slug);
  } catch {
    // ignore — redirect anyway
  }
  revalidatePath("/admin/posts");
  revalidatePath("/");
  redirect("/admin/posts");
}

// ---------------------------------------------------------------------------
// Publish / Unpublish
// ---------------------------------------------------------------------------

export async function publishPostAction(slug: string): Promise<void> {
  await updatePost(slug, { status: "published" });
  revalidatePath("/admin/posts");
  revalidatePath("/");
  revalidatePath(`/posts/${slug}`);
}

export async function unpublishPostAction(slug: string): Promise<void> {
  await updatePost(slug, { status: "draft" });
  revalidatePath("/admin/posts");
  revalidatePath("/");
  revalidatePath(`/posts/${slug}`);
}
