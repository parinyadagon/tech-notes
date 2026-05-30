"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { createProject, updateProject, deleteProject, ApiError } from "@/lib/api.server";
import { publicActionError } from "./action-error";

export type ActionState = { error?: string };

// ---------------------------------------------------------------------------
// Create
// ---------------------------------------------------------------------------

export async function createProjectAction(_prev: ActionState, formData: FormData): Promise<ActionState> {
  const name = String(formData.get("name") ?? "").trim();
  if (!name) return { error: "Name is required." };

  try {
    await createProject({
      name,
      description: String(formData.get("description") ?? ""),
      href: String(formData.get("href") ?? ""),
      demo_href: String(formData.get("demo_href") ?? "") || undefined,
      year: String(formData.get("year") ?? String(new Date().getFullYear())),
      status: (formData.get("status") as "draft" | "published") || "draft",
    });
  } catch (err) {
    if (err instanceof ApiError && err.status === 409) {
      return { error: `Project "${name}" already exists.` };
    }
    return { error: publicActionError(err, "Failed to create project.") };
  }

  revalidatePath("/secure/projects");
  revalidatePath("/projects");
  redirect("/secure/projects");
}

// ---------------------------------------------------------------------------
// Update
// ---------------------------------------------------------------------------

export async function updateProjectAction(name: string, _prev: ActionState, formData: FormData): Promise<ActionState> {
  const newName = String(formData.get("name") ?? "").trim();
  try {
    await updateProject(name, {
      name: newName && newName !== name ? newName : undefined,
      description: String(formData.get("description") ?? ""),
      href: String(formData.get("href") ?? ""),
      demo_href: String(formData.get("demo_href") ?? "") || undefined,
      year: String(formData.get("year") ?? ""),
      status: (formData.get("status") as "draft" | "published") || undefined,
    });
  } catch (err) {
    return { error: publicActionError(err, "Failed to update project.") };
  }

  const redirectName = newName || name;
  revalidatePath("/secure/projects");
  revalidatePath("/projects");
  revalidatePath(`/secure/projects/${redirectName}`);
  redirect("/secure/projects");
}

// ---------------------------------------------------------------------------
// Delete
// ---------------------------------------------------------------------------

export async function deleteProjectAction(name: string): Promise<void> {
  try {
    await deleteProject(name);
  } catch {
    // ignore — redirect anyway
  }
  revalidatePath("/secure/projects");
  revalidatePath("/projects");
  redirect("/secure/projects");
}

// ---------------------------------------------------------------------------
// Publish / Unpublish
// ---------------------------------------------------------------------------

export async function publishProjectAction(name: string): Promise<void> {
  await updateProject(name, { status: "published" });
  revalidatePath("/secure/projects");
  revalidatePath("/projects");
}

export async function unpublishProjectAction(name: string): Promise<void> {
  await updateProject(name, { status: "draft" });
  revalidatePath("/secure/projects");
  revalidatePath("/projects");
}
