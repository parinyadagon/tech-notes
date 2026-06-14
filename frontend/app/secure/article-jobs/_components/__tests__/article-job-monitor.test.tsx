import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ArticleJobMonitor } from "../article-job-monitor";
import type { ArticleJob, ArticleJobEvent } from "@/lib/api.server";

vi.mock("sonner", () => ({
  toast: {
    success: vi.fn(),
    error: vi.fn(),
  },
}));

const initialJob: ArticleJob = {
  job_id: "job-1",
  topic: "NATS contracts",
  category: "tech",
  language: "en",
  instructions: "",
  status: "running",
  current_step: "Writing",
  progress_pct: 50,
  error: "",
  created_at: "2026-01-01T00:00:00Z",
  updated_at: "2026-01-01T00:00:00Z",
};

class FakeEventSource {
  static instances: FakeEventSource[] = [];
  listeners = new Map<string, (message: MessageEvent<string>) => void>();
  withCredentials?: boolean;

  constructor(public url: string, init?: EventSourceInit) {
    this.withCredentials = init?.withCredentials;
    FakeEventSource.instances.push(this);
  }

  addEventListener(eventName: string, listener: EventListener) {
    this.listeners.set(eventName, listener as (message: MessageEvent<string>) => void);
  }

  close = vi.fn();

  emit(eventName: string, event: ArticleJobEvent) {
    this.listeners.get(eventName)?.({ data: JSON.stringify(event) } as MessageEvent<string>);
  }
}

describe("ArticleJobMonitor", () => {
  beforeEach(() => {
    FakeEventSource.instances = [];
    vi.stubGlobal("EventSource", FakeEventSource);
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => ({
        ok: true,
        json: async () => ({ data: { ...initialJob, status: "completed", article_slug: "generated-draft" } }),
      })),
    );
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("opens article job events through the same-origin proxy", () => {
    render(<ArticleJobMonitor initialJob={initialJob} />);

    expect(FakeEventSource.instances[0]?.url).toBe("/api/article-jobs/job-1/events");
    expect(FakeEventSource.instances[0]?.withCredentials).toBe(true);
  });

  it("updates the visible progress for brief events", async () => {
    render(<ArticleJobMonitor initialJob={initialJob} />);

    act(() => {
      FakeEventSource.instances[0].emit("article-job-event", {
        id: 1,
        job_id: "job-1",
        event_type: "progress",
        subject: "article.progress.job-1",
        payload_json: { step: "brief", label: "Interpreting article brief", pct: 15 },
        error: "",
        created_at: "2026-01-01T00:00:01Z",
      });
    });

    await waitFor(() => {
      expect(screen.getAllByText("Interpreting article brief").length).toBeGreaterThan(0);
      expect(screen.getByText("15%")).toBeInTheDocument();
    });
  });

  it("refreshes completed jobs through the same-origin proxy", async () => {
    render(<ArticleJobMonitor initialJob={initialJob} />);

    FakeEventSource.instances[0].emit("article-job-event", {
      id: 1,
      job_id: "job-1",
      event_type: "done",
      subject: "article.done.job-1",
      payload_json: { status: "completed" },
      error: "",
      created_at: "2026-01-01T00:00:01Z",
    });

    await waitFor(() => {
      expect(fetch).toHaveBeenCalledWith("/api/article-jobs/job-1", {
        credentials: "include",
        cache: "no-store",
      });
    });
  });

  it("cancels running jobs through the same-origin proxy", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => ({
        ok: true,
        json: async () => ({
          data: {
            ...initialJob,
            status: "failed",
            error: "article generation canceled",
          },
        }),
      })),
    );
    const user = userEvent.setup();
    render(<ArticleJobMonitor initialJob={initialJob} />);

    await user.click(screen.getByRole("button", { name: /cancel/i }));

    await waitFor(() => {
      expect(fetch).toHaveBeenCalledWith("/api/article-jobs/job-1/cancel", {
        method: "POST",
        credentials: "include",
        cache: "no-store",
      });
      expect(screen.getByText("article generation canceled")).toBeInTheDocument();
      expect(screen.queryByRole("button", { name: /cancel/i })).not.toBeInTheDocument();
    });
  });

  it("does not apply progress events after a job is terminal", async () => {
    render(
      <ArticleJobMonitor
        initialJob={{
          ...initialJob,
          status: "failed",
          current_step: "Canceled",
          error: "article generation canceled",
        }}
      />,
    );

    act(() => {
      FakeEventSource.instances[0].emit("article-job-event", {
        id: 1,
        job_id: "job-1",
        event_type: "progress",
        subject: "article.progress.job-1",
        payload_json: { step: "draft", label: "Writing draft", pct: 90 },
        error: "",
        created_at: "2026-01-01T00:00:01Z",
      });
    });

    expect(screen.getByText("Canceled")).toBeInTheDocument();
    expect(screen.queryByText("90%")).not.toBeInTheDocument();
    expect(screen.getByText("50%")).toBeInTheDocument();
  });

  it("shows informational metadata for completed jobs", () => {
    render(
      <ArticleJobMonitor
        initialJob={{
          ...initialJob,
          status: "completed",
          progress_pct: 100,
          article_slug: "generated-draft",
          slug_suggestion: "generated-go-guide",
          review: {
            status: "approved",
            overall_score: 86,
            scores: {
              brief_alignment: 5,
              factual_grounding: 4,
              coverage_depth: 4,
              readability_flow: 5,
              structure: 4,
              seo_readiness: 3,
            },
            blocking_reasons: [],
            revision_actions: [],
            verification_flags: [],
          },
          brief_summary: {
            outline_style: "how_to",
            depth: "deep_dive",
            reader_level: "advanced",
            content_goal: "teach",
            tone: "direct",
            mood: "practical",
          },
        }}
      />,
    );

    expect(screen.getByText("Brief: how_to / deep_dive / advanced / teach")).toBeInTheDocument();
    expect(screen.getByText("Review scorecard")).toBeInTheDocument();
    expect(screen.getByText("86/100")).toBeInTheDocument();
    expect(screen.getByText("Facts")).toBeInTheDocument();
    expect(screen.getAllByText("4/5").length).toBeGreaterThan(0);
    expect(screen.getByText("Tone: direct")).toBeInTheDocument();
    expect(screen.getByText("Mood: practical")).toBeInTheDocument();
    expect(screen.getByText("Suggested slug: generated-go-guide")).toBeInTheDocument();
  });

  it("shows pending score state for terminal jobs without review data", () => {
    render(
      <ArticleJobMonitor
        initialJob={{
          ...initialJob,
          status: "completed",
          progress_pct: 100,
          article_slug: "generated-draft",
        }}
      />,
    );

    expect(screen.getByText("Review scorecard")).toBeInTheDocument();
    expect(screen.getByText(/Score pending/i)).toBeInTheDocument();
  });
});
