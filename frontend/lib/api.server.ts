/**
 * Server-side only API client.
 * Requests are made server-to-server (no CORS). Secure requests forward the
 * session cookie from the incoming browser request via next/headers; public
 * reads skip cookies so Next can cache/revalidate them.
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

export type ArticleAuthor = {
  id: number;
  username: string;
};

export type SeriesNav = {
  slug: string;
  title: string;
};

export type SeriesSummary = {
  slug: string;
  title: string;
  position: number;
  total: number;
  prev: SeriesNav | null;
  next: SeriesNav | null;
};

export type Article = {
  id: number;
  slug: string;
  title: string;
  description: string;
  seo_keywords: string[];
  content: string;
  reading_time: string;
  date: string; // ISO date string
  author_id: number | null;
  author?: ArticleAuthor;
  status: "draft" | "published";
  view_count: number;
  tags: Tag[];
  series?: SeriesSummary;
  series_position?: number;
  created_at: string;
  updated_at: string;
};

export type ArticleJobStatus = "pending" | "running" | "completed" | "failed";

export type ArticleBriefSummary = {
  audience?: string;
  reader_level?: string;
  mood?: string;
  tone?: string;
  depth?: string;
  outline_style?: string;
  content_goal?: string;
  seo_intent?: string;
  special_format?: string[];
};

export type ArticleBriefSuggestion = ArticleBriefSummary & {
  title: string;
  topic: string;
  category: string;
  language: "en" | "th";
  instructions: string;
  tags: string[];
  reason: string;
};

export type ArticleReviewRevisionAction = {
  priority: "critical" | "major" | "minor" | string;
  category: string;
  action: string;
  reason?: string;
};

export type ArticleReviewHistoryEntry = {
  round: number;
  status: string;
  scores: Record<string, number>;
  overall_score: number;
  blocking_reasons: string[];
  revision_actions: ArticleReviewRevisionAction[];
  verification_flags: string[];
};

export type ArticleReviewScorecard = {
  status: string;
  overall_score: number;
  scores: Record<string, number>;
  blocking_reasons: string[];
  revision_actions: ArticleReviewRevisionAction[];
  verification_flags: string[];
  history?: ArticleReviewHistoryEntry[];
};

export type ArticleJob = {
  job_id: string;
  topic: string;
  category: string;
  language: string;
  instructions: string;
  status: ArticleJobStatus;
  current_step: string;
  progress_pct: number;
  error: string;
  article_id?: number;
  article_slug?: string;
  slug_suggestion?: string;
  brief_summary?: ArticleBriefSummary;
  review?: ArticleReviewScorecard;
  created_by_user_id?: number;
  created_at: string;
  updated_at: string;
  finished_at?: string;
};

export type ArticleJobEvent = {
  id: number;
  job_id?: string;
  event_type: "progress" | "done" | "invalid";
  subject: string;
  payload_json: unknown;
  error: string;
  created_at: string;
};

export type Series = {
  id: number;
  slug: string;
  title: string;
  description: string;
  articles: Omit<Article, "content" | "series">[];
  created_at: string;
  updated_at: string;
};

export type Project = {
  id: number;
  slug: string;
  name: string;
  description: string;
  href: string;
  demo_href: string;
  year: string;
  status: "draft" | "published";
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
const PUBLIC_REVALIDATE_SECONDS = 300;

type ServerFetchInit = RequestInit & {
  auth?: boolean;
  next?: {
    revalidate?: number | false;
  };
};

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

async function serverFetch<T>(path: string, init?: ServerFetchInit): Promise<T> {
  const { auth = true, ...fetchInit } = init ?? {};
  const sessionId = auth ? (await cookies()).get("session_id")?.value : undefined;

  const res = await fetch(`${BASE_URL}${path}`, {
    ...fetchInit,
    headers: {
      "Content-Type": "application/json",
      ...(sessionId ? { Cookie: `session_id=${sessionId}` } : {}),
      ...(fetchInit.headers ?? {}),
    },
    cache: fetchInit.cache ?? (auth ? "no-store" : undefined),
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

export async function getUsers(): Promise<User[]> {
  const res = await serverFetch<ApiResponse<User[]>>("/api/users");
  return res.data ?? [];
}

export type CreateUserPayload = {
  username: string;
  email: string;
  password: string;
  role: Role;
};

export async function createUser(payload: CreateUserPayload): Promise<User> {
  const res = await serverFetch<ApiResponse<User>>("/api/users", {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export type UpdateUserPayload = Partial<CreateUserPayload>;

export async function updateUser(id: number, payload: UpdateUserPayload): Promise<User> {
  const res = await serverFetch<ApiResponse<User>>(`/api/users/${id}`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export async function deleteUser(id: number): Promise<void> {
  await serverFetch(`/api/users/${id}`, { method: "DELETE" });
}

// ---------------------------------------------------------------------------
// Articles
// ---------------------------------------------------------------------------

export async function getArticles(page = 1, limit = 10, tag?: string, search?: string): Promise<PagedResponse<Article>> {
  const params = new URLSearchParams({ page: String(page), limit: String(limit) });
  if (tag) params.set("tag", tag);
  if (search) params.set("search", search);
  return serverFetch<PagedResponse<Article>>(`/api/articles?${params}`, { auth: false, next: { revalidate: PUBLIC_REVALIDATE_SECONDS } });
}

export async function getSecureArticles(page = 1, limit = 200, tag?: string, status?: string, search?: string): Promise<PagedResponse<Article>> {
  const params = new URLSearchParams({ page: String(page), limit: String(limit) });
  if (tag) params.set("tag", tag);
  if (status) params.set("status", status);
  if (search) params.set("search", search);
  return serverFetch<PagedResponse<Article>>(`/api/articles/secure?${params}`);
}

export async function getArticle(slug: string): Promise<Article> {
  const res = await serverFetch<ApiResponse<Article>>(`/api/articles/${slug}`, { auth: false, next: { revalidate: PUBLIC_REVALIDATE_SECONDS } });
  return res.data;
}

export async function recordArticleView(slug: string, headers?: HeadersInit): Promise<{ counted: boolean; view_count: number }> {
  const res = await serverFetch<ApiResponse<{ counted: boolean; view_count: number }>>(`/api/articles/${slug}/views`, {
    method: "POST",
    auth: false,
    cache: "no-store",
    headers,
  });
  return res.data;
}

export async function getSecureArticle(slug: string): Promise<Article> {
  const res = await serverFetch<ApiResponse<Article>>(`/api/articles/secure/${slug}`);
  return res.data;
}

export type CreateArticlePayload = {
  slug: string;
  title: string;
  description: string;
  seo_keywords: string[];
  content: string;
  reading_time: string;
  date: string;
  tags: string[];
  status?: "draft" | "published";
};

export async function createArticle(payload: CreateArticlePayload): Promise<Article> {
  const res = await serverFetch<ApiResponse<Article>>("/api/articles", {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export type UpdateArticlePayload = Partial<CreateArticlePayload>;

export async function updateArticle(slug: string, payload: UpdateArticlePayload): Promise<Article> {
  const res = await serverFetch<ApiResponse<Article>>(`/api/articles/${slug}`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export async function deleteArticle(slug: string): Promise<void> {
  await serverFetch(`/api/articles/${slug}`, { method: "DELETE" });
}

// ---------------------------------------------------------------------------
// Article Generator Jobs
// ---------------------------------------------------------------------------

export type CreateArticleJobPayload = {
  topic: string;
  category: string;
  language: string;
  instructions?: string;
};

export async function createArticleJob(payload: CreateArticleJobPayload): Promise<ArticleJob> {
  const res = await serverFetch<ApiResponse<ArticleJob>>("/api/article-jobs", {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export async function getArticleJobs(page = 1, limit = 50, status?: string, search?: string): Promise<PagedResponse<ArticleJob>> {
  const params = new URLSearchParams({ page: String(page), limit: String(limit) });
  if (status) params.set("status", status);
  if (search) params.set("search", search);
  return serverFetch<PagedResponse<ArticleJob>>(`/api/article-jobs?${params}`);
}

export async function getArticleJob(jobId: string): Promise<ArticleJob> {
  const res = await serverFetch<ApiResponse<ArticleJob>>(`/api/article-jobs/${jobId}`);
  return res.data;
}

export async function getArticleJobByArticleSlug(slug: string): Promise<ArticleJob> {
  const res = await serverFetch<ApiResponse<ArticleJob>>(`/api/article-jobs/by-article/${encodeURIComponent(slug)}`);
  return res.data;
}

// ---------------------------------------------------------------------------
// Projects
// ---------------------------------------------------------------------------

export async function getProjects(page = 1, limit = 10): Promise<PagedResponse<Project>> {
  const params = new URLSearchParams({ page: String(page), limit: String(limit) });
  return serverFetch<PagedResponse<Project>>(`/api/projects?${params}`, { auth: false, next: { revalidate: PUBLIC_REVALIDATE_SECONDS } });
}

export async function getSecureProjects(page = 1, limit = 200): Promise<PagedResponse<Project>> {
  const params = new URLSearchParams({ page: String(page), limit: String(limit) });
  return serverFetch<PagedResponse<Project>>(`/api/projects/secure?${params}`);
}

export async function getProject(slug: string): Promise<Project> {
  const res = await serverFetch<ApiResponse<Project>>(`/api/projects/${encodeURIComponent(slug)}`, { auth: false, next: { revalidate: PUBLIC_REVALIDATE_SECONDS } });
  return res.data;
}

export async function getSecureProject(slug: string): Promise<Project> {
  const res = await serverFetch<ApiResponse<Project>>(`/api/projects/secure/${encodeURIComponent(slug)}`);
  return res.data;
}

export type CreateProjectPayload = {
  name: string;
  description: string;
  href: string;
  demo_href?: string;
  year: string;
  status?: "draft" | "published";
};

export async function createProject(payload: CreateProjectPayload): Promise<Project> {
  const res = await serverFetch<ApiResponse<Project>>("/api/projects", {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export type UpdateProjectPayload = Partial<Omit<CreateProjectPayload, "name">> & { name?: string };

export async function updateProject(slug: string, payload: UpdateProjectPayload): Promise<Project> {
  const res = await serverFetch<ApiResponse<Project>>(`/api/projects/${encodeURIComponent(slug)}`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export async function deleteProject(slug: string): Promise<void> {
  await serverFetch(`/api/projects/${encodeURIComponent(slug)}`, { method: "DELETE" });
}

// ---------------------------------------------------------------------------
// Series
// ---------------------------------------------------------------------------

export async function getSeriesList(): Promise<Series[]> {
  const res = await serverFetch<ApiResponse<Series[]>>("/api/series", { auth: false, next: { revalidate: PUBLIC_REVALIDATE_SECONDS } });
  return res.data ?? [];
}

export async function getSecureSeriesList(): Promise<Series[]> {
  const res = await serverFetch<ApiResponse<Series[]>>("/api/series/secure");
  return res.data ?? [];
}

export async function getSeries(slug: string): Promise<Series> {
  const res = await serverFetch<ApiResponse<Series>>(`/api/series/${slug}`, { auth: false, next: { revalidate: PUBLIC_REVALIDATE_SECONDS } });
  return res.data;
}

export async function getSecureSeries(slug: string): Promise<Series> {
  const res = await serverFetch<ApiResponse<Series>>(`/api/series/secure/${slug}`);
  return res.data;
}

export type CreateSeriesPayload = {
  slug: string;
  title: string;
  description?: string;
};

export async function createSeries(payload: CreateSeriesPayload): Promise<Series> {
  const res = await serverFetch<ApiResponse<Series>>("/api/series", {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export async function updateSeries(slug: string, payload: Partial<Omit<CreateSeriesPayload, "slug">>): Promise<Series> {
  const res = await serverFetch<ApiResponse<Series>>(`/api/series/${slug}`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export async function deleteSeries(slug: string): Promise<void> {
  await serverFetch(`/api/series/${slug}`, { method: "DELETE" });
}

export async function assignArticleToSeries(articleSlug: string, payload: { series_slug: string | null; position?: number }): Promise<void> {
  await serverFetch(`/api/articles/${articleSlug}/series`, {
    method: "PATCH",
    body: JSON.stringify(payload),
  });
}

export async function batchAssignArticlesToSeries(seriesSlug: string, articles: { slug: string; position: number }[]): Promise<void> {
  await serverFetch(`/api/series/${seriesSlug}/articles/batch`, {
    method: "POST",
    body: JSON.stringify({ articles }),
  });
}

// ---------------------------------------------------------------------------
// AI configuration (admin only)
// ---------------------------------------------------------------------------

export type AIProvider = "openai" | "gemini" | "deepseek";
export type AIReasoning = "off" | "low" | "medium" | "high";

export type AICredentialProfile = {
  id: string;
  name: string;
  provider: AIProvider;
  masked_api_key: string;
  created_at: string;
  updated_at: string;
};

export type AIAgentConfig = {
  agent_id: string;
  credential_profile_id: string;
  credential_name?: string;
  provider?: AIProvider;
  model: string;
  temperature: number;
  reasoning: AIReasoning;
  request_timeout_seconds: number;
  max_retries: number;
  configured: boolean;
  updated_at?: string;
};

export type AIAgentConfigInput = Pick<
  AIAgentConfig,
  "credential_profile_id" | "model" | "temperature" | "reasoning" | "request_timeout_seconds" | "max_retries"
>;

export type AIConfigTestResult = {
  schema_version: "article-config.v1";
  test_id: string;
  status: "passed" | "failed";
  error_code: string;
  error: string;
};

export async function getAICredentials(): Promise<AICredentialProfile[]> {
  const res = await serverFetch<ApiResponse<AICredentialProfile[]>>("/api/ai-config/credentials");
  return res.data ?? [];
}

export async function testNewAICredential(payload: { provider: AIProvider; api_key: string }): Promise<AIConfigTestResult> {
  const res = await serverFetch<ApiResponse<AIConfigTestResult>>("/api/ai-config/credential-tests", {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export async function testStoredAICredential(id: string): Promise<AIConfigTestResult> {
  const res = await serverFetch<ApiResponse<AIConfigTestResult>>(`/api/ai-config/credentials/${encodeURIComponent(id)}/tests`, {
    method: "POST",
  });
  return res.data;
}

export async function createAICredential(payload: { name: string; test_id: string }): Promise<AICredentialProfile> {
  const res = await serverFetch<ApiResponse<AICredentialProfile>>("/api/ai-config/credentials", {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export async function updateAICredentialName(id: string, name: string): Promise<AICredentialProfile> {
  const res = await serverFetch<ApiResponse<AICredentialProfile>>(`/api/ai-config/credentials/${encodeURIComponent(id)}`, {
    method: "PUT",
    body: JSON.stringify({ name }),
  });
  return res.data;
}

export async function testAICredentialReplacement(id: string, apiKey: string): Promise<AIConfigTestResult> {
  const res = await serverFetch<ApiResponse<AIConfigTestResult>>(`/api/ai-config/credentials/${encodeURIComponent(id)}/replacement-tests`, {
    method: "POST",
    body: JSON.stringify({ api_key: apiKey }),
  });
  return res.data;
}

export async function replaceAICredential(id: string, testId: string): Promise<AICredentialProfile> {
  const res = await serverFetch<ApiResponse<AICredentialProfile>>(`/api/ai-config/credentials/${encodeURIComponent(id)}/replace`, {
    method: "POST",
    body: JSON.stringify({ test_id: testId }),
  });
  return res.data;
}

export async function getAIAgentConfigs(): Promise<AIAgentConfig[]> {
  const res = await serverFetch<ApiResponse<AIAgentConfig[]>>("/api/ai-config/agents");
  return res.data ?? [];
}

export async function testAIAgentConfig(agentId: string, payload: AIAgentConfigInput): Promise<AIConfigTestResult> {
  const res = await serverFetch<ApiResponse<AIConfigTestResult>>(`/api/ai-config/agents/${encodeURIComponent(agentId)}/tests`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return res.data;
}

export async function saveAIAgentConfig(agentId: string, testId: string): Promise<AIAgentConfig> {
  const res = await serverFetch<ApiResponse<AIAgentConfig>>(`/api/ai-config/agents/${encodeURIComponent(agentId)}`, {
    method: "PUT",
    body: JSON.stringify({ test_id: testId }),
  });
  return res.data;
}
