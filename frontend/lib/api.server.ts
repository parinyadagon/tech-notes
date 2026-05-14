/**
 * Server-side only API client.
 * All requests are made server-to-server (no CORS), forwarding the session
 * cookie from the incoming browser request via next/headers.
 *
 * DO NOT import this file in client components.
 */
import { cookies } from "next/headers";

export type Role = "admin" | "author";

export type User = {
  id: number;
  username: string;
  email: string;
  role: Role;
};

export type Tag = {
  id: number;
  name: string;
};

export type Post = {
  id: number;
  slug: string;
  title: string;
  description: string;
  content: string;
  reading_time: string;
  date: string; // ISO date string
  author_id: number | null;
  status: "draft" | "published";
  tags: Tag[];
  created_at: string;
  updated_at: string;
};

export type Project = {
  id: number;
  name: string;
  description: string;
  href: string;
  year: string;
  author_id: number | null;
  created_at: string;
  updated_at: string;
};

export type PagedResponse<T> = {
  data: T[] | null;
  total: number;
  page: number;
  limit: number;
};

export type ApiResponse<T> = { data: T };

// ---------------------------------------------------------------------------
// Base fetch
// ---------------------------------------------------------------------------

const BASE_URL = process.env.API_URL ?? "http://localhost:8080";

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

async function serverFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const cookieStore = await cookies();
  const sessionId = cookieStore.get("session_id")?.value;

  const res = await fetch(`${BASE_URL}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(sessionId ? { Cookie: `session_id=${sessionId}` } : {}),
      ...(init?.headers ?? {}),
    },
    // Disable Next.js data cache for all API calls so data is always fresh.
    cache: "no-store",
  });

  if (!res.ok) {
    let message = res.statusText;
    try {
      const body = await res.json();
      message = body.message ?? message;
    } catch {
      // ignore
    }
    throw new ApiError(res.status, message);
  }

  return res.json() as Promise<T>;
}

// ---------------------------------------------------------------------------
// Auth
// ---------------------------------------------------------------------------

export type LoginPayload = { email: string; password: string };

/**
 * Login — returns the Go Set-Cookie header value so the caller (server action)
 * can forward it to the browser via next/headers cookies().set().
 */
export async function loginRaw(payload: LoginPayload): Promise<{ user: User; setCookie: string | null }> {
  const BASE_URL_RAW = process.env.API_URL ?? "http://localhost:8080";
  const res = await fetch(`${BASE_URL_RAW}/api/auth/login`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
    cache: "no-store",
  });
  if (!res.ok) {
    let message = res.statusText;
    try {
      const body = await res.json();
      message = body.message ?? message;
    } catch {
      // ignore
    }
    throw new ApiError(res.status, message);
  }
  const body: ApiResponse<User> = await res.json();
  return { user: body.data, setCookie: res.headers.get("set-cookie") };
}

export async function logoutRaw(): Promise<void> {
  await serverFetch("/api/auth/logout", { method: "POST" });
}

export async function getMe(): Promise<User> {
  const res = await serverFetch<ApiResponse<User>>("/api/auth/me");
  return res.data;
}

// ---------------------------------------------------------------------------
// Posts
// ---------------------------------------------------------------------------

export async function getPosts(page = 1, limit = 10, tag?: string): Promise<PagedResponse<Post>> {
  const params = new URLSearchParams({ page: String(page), limit: String(limit) });
  if (tag) params.set("tag", tag);
  return serverFetch<PagedResponse<Post>>(`/api/posts?${params}`);
}

export async function getAdminPosts(page = 1, limit = 200, tag?: string, status?: string): Promise<PagedResponse<Post>> {
  const params = new URLSearchParams({ page: String(page), limit: String(limit) });
  if (tag) params.set("tag", tag);
  if (status) params.set("status", status);
  return serverFetch<PagedResponse<Post>>(`/api/posts/admin?${params}`);
}

export async function getPost(slug: string): Promise<Post> {
  const res = await serverFetch<ApiResponse<Post>>(`/api/posts/${slug}`);
  return res.data;
}

export type CreatePostPayload = {
  slug: string;
  title: string;
  description: string;
  content: string;
  reading_time: string;
  date: string;
  tags: string[];
  status?: "draft" | "published";
};

export async function createPost(payload: CreatePostPayload): Promise<Post> {
  const res = await serverFetch<ApiResponse<Post>>("/api/posts", {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export type UpdatePostPayload = Partial<Omit<CreatePostPayload, "slug">>;

export async function updatePost(slug: string, payload: UpdatePostPayload): Promise<Post> {
  const res = await serverFetch<ApiResponse<Post>>(`/api/posts/${slug}`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export async function deletePost(slug: string): Promise<void> {
  await serverFetch(`/api/posts/${slug}`, { method: "DELETE" });
}

// ---------------------------------------------------------------------------
// Projects
// ---------------------------------------------------------------------------

export async function getProjects(page = 1, limit = 10): Promise<PagedResponse<Project>> {
  const params = new URLSearchParams({ page: String(page), limit: String(limit) });
  return serverFetch<PagedResponse<Project>>(`/api/projects?${params}`);
}

export async function getProject(name: string): Promise<Project> {
  const res = await serverFetch<ApiResponse<Project>>(`/api/projects/${name}`);
  return res.data;
}

export type CreateProjectPayload = {
  name: string;
  description: string;
  href: string;
  year: string;
};

export async function createProject(payload: CreateProjectPayload): Promise<Project> {
  const res = await serverFetch<ApiResponse<Project>>("/api/projects", {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export type UpdateProjectPayload = Partial<Omit<CreateProjectPayload, "name">>;

export async function updateProject(name: string, payload: UpdateProjectPayload): Promise<Project> {
  const res = await serverFetch<ApiResponse<Project>>(`/api/projects/${name}`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export async function deleteProject(name: string): Promise<void> {
  await serverFetch(`/api/projects/${name}`, { method: "DELETE" });
}
