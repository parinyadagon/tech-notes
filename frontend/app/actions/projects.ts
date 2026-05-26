"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { createProject, updateProject, deleteProject, ApiError } from "@/lib/api.server";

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
      year: String(formData.get("year") ?? String(new Date().getFullYear())),
    });
  } catch (err) {
    if (err instanceof ApiError && err.status === 409) {
      return { error: `Project "${name}" already exists.` };
    }
    return { error: err instanceof ApiError ? err.message : "Failed to create project." };
  }

  revalidatePath("/secure/projects");
  revalidatePath("/projects");
  redirect("/secure/projects");
}

// ---------------------------------------------------------------------------
// Update
// ---------------------------------------------------------------------------

export async function updateProjectAction(name: string, _prev: ActionState, formData: FormData): Promise<ActionState> {
  try {
    await updateProject(name, {
      description: String(formData.get("description") ?? ""),
      href: String(formData.get("href") ?? ""),
      year: String(formData.get("year") ?? ""),
    });
  } catch (err) {
    return { error: err instanceof ApiError ? err.message : "Failed to update project." };
  }

  revalidatePath("/secure/projects");
  revalidatePath("/projects");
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
