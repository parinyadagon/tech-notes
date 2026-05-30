import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("next/cache", () => ({
  revalidatePath: vi.fn(),
}));

vi.mock("next/navigation", () => ({
  redirect: vi.fn(),
}));

vi.mock("@/lib/api.server", () => {
  class ApiError extends Error {
    status: number;
    constructor(status: number, message: string) {
      super(message);
      this.name = "ApiError";
      this.status = status;
    }
  }
  return {
    ApiError,
    createProject: vi.fn(),
    updateProject: vi.fn(),
    deleteProject: vi.fn(),
  };
});

import {
  createProjectAction,
  deleteProjectAction,
  publishProjectAction,
  unpublishProjectAction,
  updateProjectAction,
} from "@/app/actions/projects";
import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { ApiError, createProject, deleteProject, updateProject } from "@/lib/api.server";

function makeFormData(fields: Record<string, string>): FormData {
  const formData = new FormData();
  Object.entries(fields).forEach(([key, value]) => formData.set(key, value));
  return formData;
}

const projectForm = {
  name: "portfolio-tool",
  description: "A useful tool",
  href: "https://github.com/example/tool",
  demo_href: "https://example.com",
  year: "2026",
  status: "published",
};

describe("project actions", () => {
  beforeEach(() => {
    vi.resetAllMocks();
  });

  it("creates a project with normalized payload and redirects", async () => {
    await createProjectAction({}, makeFormData(projectForm));

    expect(createProject).toHaveBeenCalledWith({
      name: "portfolio-tool",
      description: "A useful tool",
      href: "https://github.com/example/tool",
      demo_href: "https://example.com",
      year: "2026",
      status: "published",
    });
    expect(revalidatePath).toHaveBeenCalledWith("/secure/projects");
    expect(revalidatePath).toHaveBeenCalledWith("/projects");
    expect(redirect).toHaveBeenCalledWith("/secure/projects");
  });

  it("returns validation error before creating a project without a name", async () => {
    const result = await createProjectAction({}, makeFormData({ ...projectForm, name: " " }));

    expect(result.error).toBe("Name is required.");
    expect(createProject).not.toHaveBeenCalled();
  });

  it("returns friendly conflict error when project name already exists", async () => {
    vi.mocked(createProject).mockRejectedValue(new ApiError(409, "already exists"));

    const result = await createProjectAction({}, makeFormData(projectForm));

    expect(result.error).toBe('Project "portfolio-tool" already exists.');
    expect(redirect).not.toHaveBeenCalled();
  });

  it("returns safe fallback when project create fails with a server error", async () => {
    vi.mocked(createProject).mockRejectedValue(new ApiError(500, "database password leaked"));

    const result = await createProjectAction({}, makeFormData(projectForm));

    expect(result.error).toBe("Failed to create project.");
    expect(result.error).not.toContain("database");
  });

  it("updates a project with renamed slug and status then redirects", async () => {
    await updateProjectAction("old-tool", {}, makeFormData(projectForm));

    expect(updateProject).toHaveBeenCalledWith("old-tool", {
      name: "portfolio-tool",
      description: "A useful tool",
      href: "https://github.com/example/tool",
      demo_href: "https://example.com",
      year: "2026",
      status: "published",
    });
    expect(revalidatePath).toHaveBeenCalledWith("/secure/projects");
    expect(revalidatePath).toHaveBeenCalledWith("/projects");
    expect(revalidatePath).toHaveBeenCalledWith("/secure/projects/portfolio-tool");
    expect(redirect).toHaveBeenCalledWith("/secure/projects");
  });

  it("omits project name update when the submitted name is unchanged", async () => {
    await updateProjectAction("portfolio-tool", {}, makeFormData(projectForm));

    expect(updateProject).toHaveBeenCalledWith("portfolio-tool", expect.objectContaining({ name: undefined }));
  });

  it("returns safe fallback when project update fails with a server error", async () => {
    vi.mocked(updateProject).mockRejectedValue(new ApiError(500, "stack trace"));

    const result = await updateProjectAction("old-tool", {}, makeFormData(projectForm));

    expect(result.error).toBe("Failed to update project.");
    expect(result.error).not.toContain("stack");
  });

  it("deletes a project and redirects even when delete fails", async () => {
    vi.mocked(deleteProject).mockRejectedValue(new Error("network down"));

    await deleteProjectAction("portfolio-tool");

    expect(deleteProject).toHaveBeenCalledWith("portfolio-tool");
    expect(revalidatePath).toHaveBeenCalledWith("/secure/projects");
    expect(revalidatePath).toHaveBeenCalledWith("/projects");
    expect(redirect).toHaveBeenCalledWith("/secure/projects");
  });

  it("publishes a project by setting status to published", async () => {
    await publishProjectAction("portfolio-tool");

    expect(updateProject).toHaveBeenCalledWith("portfolio-tool", { status: "published" });
    expect(revalidatePath).toHaveBeenCalledWith("/secure/projects");
    expect(revalidatePath).toHaveBeenCalledWith("/projects");
  });

  it("unpublishes a project by setting status to draft", async () => {
    await unpublishProjectAction("portfolio-tool");

    expect(updateProject).toHaveBeenCalledWith("portfolio-tool", { status: "draft" });
    expect(revalidatePath).toHaveBeenCalledWith("/secure/projects");
    expect(revalidatePath).toHaveBeenCalledWith("/projects");
  });
});
