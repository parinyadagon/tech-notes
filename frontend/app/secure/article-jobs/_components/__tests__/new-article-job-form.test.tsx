import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { NewArticleJobForm } from "../new-article-job-form";

vi.mock("@/app/actions/article-jobs", () => ({
  createArticleJobAction: vi.fn(),
}));

const suggestions = [
  {
    title: "Production guide",
    topic: "Building production-ready NATS article workers",
    category: "backend",
    language: "en",
    instructions: "Audience: backend engineers\nTone: practical",
    tags: ["nats", "go"],
    reason: "Best for a practical implementation article.",
    audience: "backend engineers",
    reader_level: "advanced",
    mood: "confident",
    tone: "practical",
    depth: "deep_dive",
    outline_style: "how_to",
    content_goal: "teach",
    seo_intent: "informational",
    special_format: ["checklist"],
  },
  {
    title: "Beginner explainer",
    topic: "Understanding NATS article workers",
    category: "learning",
    language: "en",
    instructions: "Audience: software developers",
    tags: ["nats"],
    reason: "Best for readers new to queues.",
  },
  {
    title: "Failure modes",
    topic: "Handling worker failures in article generation",
    category: "devops",
    language: "en",
    instructions: "Focus on timeouts.",
    tags: ["reliability"],
    reason: "Best for reliability-focused readers.",
  },
];

describe("NewArticleJobForm", () => {
  beforeEach(() => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => ({
        ok: true,
        json: async () => ({ data: { suggestions } }),
      })),
    );
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("suggests options and fills the editable draft form", async () => {
    const user = userEvent.setup();
    render(<NewArticleJobForm />);

    await user.type(screen.getByPlaceholderText("NATS worker for article generation"), "NATS workers");
    await user.click(screen.getByRole("button", { name: /suggest briefs/i }));

    expect(await screen.findByText("Production guide")).toBeInTheDocument();
    expect(fetch).toHaveBeenCalledWith(
      "/api/article-jobs/suggestions",
      expect.objectContaining({
        method: "POST",
        credentials: "include",
        cache: "no-store",
      }),
    );

    await user.click(screen.getAllByRole("button", { name: /use this/i })[0]);

    await waitFor(() => {
      expect(screen.getByDisplayValue("backend")).toBeInTheDocument();
      expect(screen.getByDisplayValue(/Audience: backend engineers/)).toBeInTheDocument();
      expect(screen.getByRole("button", { name: /generate draft/i })).toBeEnabled();
    });
  });

  it("opens the manual form when suggestions fail", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => ({
        ok: false,
        json: async () => ({ message: "Article generator is disabled or unavailable." }),
      })),
    );
    const user = userEvent.setup();
    render(<NewArticleJobForm />);

    await user.type(screen.getByPlaceholderText("NATS worker for article generation"), "NATS workers");
    await user.click(screen.getByRole("button", { name: /suggest briefs/i }));

    expect(await screen.findByText("Article generator is disabled or unavailable.")).toBeInTheDocument();
    expect(screen.getByDisplayValue("tech")).toBeInTheDocument();
  });

  it("cancels an in-flight suggestion request without opening the manual fallback", async () => {
    const user = userEvent.setup();
    const abortSpy = vi.fn();
    vi.stubGlobal(
      "fetch",
      vi.fn((_url, init) => {
        const signal = (init as RequestInit).signal as AbortSignal;
        signal.addEventListener("abort", abortSpy);
        return new Promise(() => undefined);
      }),
    );
    render(<NewArticleJobForm />);

    await user.type(screen.getByPlaceholderText("NATS worker for article generation"), "NATS workers");
    await user.click(screen.getByRole("button", { name: /suggest briefs/i }));
    await user.click(await screen.findByRole("button", { name: /cancel/i }));

    await waitFor(() => {
      expect(abortSpy).toHaveBeenCalledTimes(1);
      expect(screen.queryByRole("button", { name: /cancel/i })).not.toBeInTheDocument();
      expect(screen.queryByRole("button", { name: /generate draft/i })).not.toBeInTheDocument();
    });
  });

  it("ignores stale suggestion responses that resolve after cancel", async () => {
    const user = userEvent.setup();
    let resolveFetch: ((response: Response) => void) | undefined;
    vi.stubGlobal(
      "fetch",
      vi.fn(
        () =>
          new Promise<Response>((resolve) => {
            resolveFetch = resolve;
          }),
      ),
    );
    render(<NewArticleJobForm />);

    await user.type(screen.getByPlaceholderText("NATS worker for article generation"), "NATS workers");
    await user.click(screen.getByRole("button", { name: /suggest briefs/i }));
    await user.click(await screen.findByRole("button", { name: /cancel/i }));

    resolveFetch?.(
      new Response(JSON.stringify({ data: { suggestions } }), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      }),
    );

    await waitFor(() => {
      expect(screen.queryByText("Production guide")).not.toBeInTheDocument();
      expect(screen.queryByText(/could not suggest/i)).not.toBeInTheDocument();
    });
  });
});
