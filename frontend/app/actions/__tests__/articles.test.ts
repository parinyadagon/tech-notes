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
    createArticle: vi.fn(),
    updateArticle: vi.fn(),
    deleteArticle: vi.fn(),
  };
});

import {
  createArticleAction,
  deleteArticleAction,
  publishArticleAction,
  unpublishArticleAction,
  updateArticleAction,
} from "@/app/actions/articles";
import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { ApiError, createArticle, deleteArticle, updateArticle } from "@/lib/api.server";

function makeFormData(fields: Record<string, string>): FormData {
  const formData = new FormData();
  Object.entries(fields).forEach(([key, value]) => formData.set(key, value));
  return formData;
}

const articleForm = {
  slug: "custom-post",
  title: "Custom Post",
  description: "A short description",
  seo_keywords: "go guide, backend seo, ",
  content: "Body",
  reading_time: "4 min read",
  date: "2026-05-30",
  tags: "go, testing, ",
  status: "published",
};

function articleResponse(slug = "custom-post") {
  return {
    id: 1,
    slug,
    title: "Custom Post",
    description: "",
    seo_keywords: [],
    content: "Body",
    reading_time: "4 min read",
    date: "2026-05-30",
    author_id: 1,
    status: "published" as const,
    view_count: 0,
    tags: [],
    created_at: "2026-05-30T00:00:00Z",
    updated_at: "2026-05-30T00:00:00Z",
  };
}

describe("article actions", () => {
  beforeEach(() => {
    vi.resetAllMocks();
    vi.mocked(updateArticle).mockResolvedValue(articleResponse());
  });

  it("creates an article with normalized payload and redirects", async () => {
    await createArticleAction({}, makeFormData(articleForm));

    expect(createArticle).toHaveBeenCalledWith({
      slug: "custom-post",
      title: "Custom Post",
      description: "A short description",
      seo_keywords: ["go guide", "backend seo"],
      content: "Body",
      reading_time: "4 min read",
      date: "2026-05-30",
      tags: ["go", "testing"],
      status: "published",
    });
    expect(revalidatePath).toHaveBeenCalledWith("/secure/articles");
    expect(revalidatePath).toHaveBeenCalledWith("/");
    expect(redirect).toHaveBeenCalledWith("/secure/articles");
  });

  it("slugifies the title when creating without an explicit slug", async () => {
    await createArticleAction({}, makeFormData({ ...articleForm, slug: "", title: "Hello World" }));

    expect(createArticle).toHaveBeenCalledWith(expect.objectContaining({ slug: "hello-world", title: "Hello World" }));
  });

  it("returns friendly conflict error when article slug already exists", async () => {
    vi.mocked(createArticle).mockRejectedValue(new ApiError(409, "already exists"));

    const result = await createArticleAction({}, makeFormData(articleForm));

    expect(result.error).toBe('Slug "custom-post" already exists.');
    expect(redirect).not.toHaveBeenCalled();
  });

  it("returns safe fallback when article create fails with a server error", async () => {
    vi.mocked(createArticle).mockRejectedValue(new ApiError(500, "database password leaked"));

    const result = await createArticleAction({}, makeFormData(articleForm));

    expect(result.error).toBe("Failed to create article.");
    expect(result.error).not.toContain("database");
  });

  it("updates an article with status and tags then redirects", async () => {
    await updateArticleAction("custom-post", {}, makeFormData(articleForm));

    expect(updateArticle).toHaveBeenCalledWith("custom-post", {
      slug: "custom-post",
      title: "Custom Post",
      description: "A short description",
      seo_keywords: ["go guide", "backend seo"],
      content: "Body",
      reading_time: "4 min read",
      date: "2026-05-30",
      tags: ["go", "testing"],
      status: "published",
    });
    expect(revalidatePath).toHaveBeenCalledWith("/secure/articles");
    expect(revalidatePath).toHaveBeenCalledWith("/");
    expect(revalidatePath).toHaveBeenCalledWith("/articles/custom-post");
    expect(revalidatePath).toHaveBeenCalledWith("/secure/articles/custom-post");
    expect(redirect).toHaveBeenCalledWith("/secure/articles");
  });

  it("updates an article slug and revalidates old and new article paths", async () => {
    vi.mocked(updateArticle).mockResolvedValue(articleResponse("renamed-post"));

    await updateArticleAction("custom-post", {}, makeFormData({ ...articleForm, slug: "renamed-post" }));

    expect(updateArticle).toHaveBeenCalledWith("custom-post", expect.objectContaining({ slug: "renamed-post" }));
    expect(revalidatePath).toHaveBeenCalledWith("/articles/custom-post");
    expect(revalidatePath).toHaveBeenCalledWith("/articles/renamed-post");
    expect(revalidatePath).toHaveBeenCalledWith("/secure/articles/custom-post");
    expect(revalidatePath).toHaveBeenCalledWith("/secure/articles/renamed-post");
  });

  it("returns friendly conflict error when updated article slug already exists", async () => {
    vi.mocked(updateArticle).mockRejectedValue(new ApiError(409, "already exists"));

    const result = await updateArticleAction("custom-post", {}, makeFormData({ ...articleForm, slug: "renamed-post" }));

    expect(result.error).toBe('Slug "renamed-post" already exists.');
    expect(redirect).not.toHaveBeenCalled();
  });

  it("returns safe fallback when article update fails with a server error", async () => {
    vi.mocked(updateArticle).mockRejectedValue(new ApiError(500, "stack trace"));

    const result = await updateArticleAction("custom-post", {}, makeFormData(articleForm));

    expect(result.error).toBe("Failed to update article.");
    expect(result.error).not.toContain("stack");
  });

  it("deletes an article and redirects even when delete fails", async () => {
    vi.mocked(deleteArticle).mockRejectedValue(new Error("network down"));

    await deleteArticleAction("custom-post");

    expect(deleteArticle).toHaveBeenCalledWith("custom-post");
    expect(revalidatePath).toHaveBeenCalledWith("/secure/articles");
    expect(revalidatePath).toHaveBeenCalledWith("/");
    expect(redirect).toHaveBeenCalledWith("/secure/articles");
  });

  it("publishes an article by setting status to published", async () => {
    await publishArticleAction("custom-post");

    expect(updateArticle).toHaveBeenCalledWith("custom-post", { status: "published" });
    expect(revalidatePath).toHaveBeenCalledWith("/secure/articles");
    expect(revalidatePath).toHaveBeenCalledWith("/");
    expect(revalidatePath).toHaveBeenCalledWith("/articles/custom-post");
  });

  it("unpublishes an article by setting status to draft", async () => {
    await unpublishArticleAction("custom-post");

    expect(updateArticle).toHaveBeenCalledWith("custom-post", { status: "draft" });
    expect(revalidatePath).toHaveBeenCalledWith("/secure/articles");
    expect(revalidatePath).toHaveBeenCalledWith("/");
    expect(revalidatePath).toHaveBeenCalledWith("/articles/custom-post");
  });
});
