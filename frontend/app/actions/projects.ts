"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { createProject, updateProject, deleteProject, ApiError } from "@/lib/api.server";
import { setActionToast } from "@/lib/action-toast.server";
import { publicActionError } from "./action-error";

export type ActionState = { error?: string };

// ---------------------------------------------------------------------------
// Create
// ---------------------------------------------------------------------------

export async function createProjectAction(_prev: ActionState, formData: FormData): Promise<ActionState> {
  const name = String(formData.get("name") ?? "").trim();
  if (!name) return { error: "Name is required." };

  let slug = "";
  try {
    const project = await createProject({
      name,
      description: String(formData.get("description") ?? ""),
      href: String(formData.get("href") ?? ""),
      demo_href: String(formData.get("demo_href") ?? "") || undefined,
      year: String(formData.get("year") ?? String(new Date().getFullYear())),
      status: (formData.get("status") as "draft" | "published") || "draft",
    });
    slug = project?.slug ?? "";
  } catch (err) {
    if (err instanceof ApiError && err.status === 409) {
      return { error: `Project "${name}" already exists.` };
    }
    return { error: publicActionError(err, "Failed to create project.") };
  }

  revalidatePath("/secure/projects");
  revalidatePath("/projects");
  if (slug) revalidatePath(`/projects/${slug}`);
  await setActionToast({
    type: "success",
    message: "Project created",
    description: `"${name}" is ready in the project list.`,
  });
  redirect("/secure/projects");
}

// ---------------------------------------------------------------------------
// Update
// ---------------------------------------------------------------------------

export async function updateProjectAction(slug: string, _prev: ActionState, formData: FormData): Promise<ActionState> {
  const newName = String(formData.get("name") ?? "").trim();
  try {
    await updateProject(slug, {
      name: newName || undefined,
      description: String(formData.get("description") ?? ""),
      href: String(formData.get("href") ?? ""),
      demo_href: String(formData.get("demo_href") ?? "") || undefined,
      year: String(formData.get("year") ?? ""),
      status: (formData.get("status") as "draft" | "published") || undefined,
    });
  } catch (err) {
    return { error: publicActionError(err, "Failed to update project.") };
  }

  revalidatePath("/secure/projects");
  revalidatePath("/projects");
  revalidatePath(`/secure/projects/${slug}`);
  revalidatePath(`/projects/${slug}`);
  await setActionToast({
    type: "success",
    message: "Project updated",
    description: "Your changes were saved.",
  });
  redirect("/secure/projects");
}

// ---------------------------------------------------------------------------
// Delete
// ---------------------------------------------------------------------------

export async function deleteProjectAction(slug: string): Promise<void> {
  let failed = false;
  try {
    await deleteProject(slug);
  } catch {
    failed = true;
    // ignore - redirect anyway
  }
  revalidatePath("/secure/projects");
  revalidatePath("/projects");
  revalidatePath(`/projects/${slug}`);
  await setActionToast(
    failed
      ? { type: "error", message: "Project delete failed", description: "The list was refreshed, but the project may still exist." }
      : { type: "success", message: "Project deleted" },
  );
  redirect("/secure/projects");
}

// ---------------------------------------------------------------------------
// Publish / Unpublish
// ---------------------------------------------------------------------------

export async function publishProjectAction(slug: string): Promise<void> {
  await updateProject(slug, { status: "published" });
  revalidatePath("/secure/projects");
  revalidatePath("/projects");
  revalidatePath(`/projects/${slug}`);
}

export async function unpublishProjectAction(slug: string): Promise<void> {
  await updateProject(slug, { status: "draft" });
  revalidatePath("/secure/projects");
  revalidatePath("/projects");
  revalidatePath(`/projects/${slug}`);
}
