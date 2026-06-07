import { render, waitFor } from "@testing-library/react";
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
});
