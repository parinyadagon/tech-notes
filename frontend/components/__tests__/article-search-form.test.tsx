import { beforeEach, describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ArticleSearchForm } from "@/components/article-search-form";

const push = vi.fn();

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push }),
}));

describe("ArticleSearchForm", () => {
  beforeEach(() => {
    push.mockClear();
  });

  it("submits trimmed public article search to the home route", async () => {
    const user = userEvent.setup();
    render(<ArticleSearchForm action="/" />);

    await user.type(screen.getByPlaceholderText("Search articles"), "  systems  ");
    await user.click(screen.getByRole("button", { name: "Search" }));

    expect(push).toHaveBeenCalledWith("/?search=systems");
  });

  it("preserves secure article status when searching", async () => {
    const user = userEvent.setup();
    render(<ArticleSearchForm action="/secure/articles" status="draft" />);

    expect(screen.getByDisplayValue("draft")).toHaveAttribute("type", "hidden");

    await user.type(screen.getByPlaceholderText("Search articles"), "notes");
    await user.click(screen.getByRole("button", { name: "Search" }));

    expect(push).toHaveBeenCalledWith("/secure/articles?status=draft&search=notes");
  });

  it("clears search while keeping the selected status filter", async () => {
    const user = userEvent.setup();
    render(<ArticleSearchForm action="/secure/articles" status="published" search="go" />);

    await user.click(screen.getByRole("button", { name: "Clear search" }));

    expect(push).toHaveBeenCalledWith("/secure/articles?status=published");
  });

  it("disables submit while the search box is blank", async () => {
    const user = userEvent.setup();
    render(<ArticleSearchForm action="/" search="go" />);
    const input = screen.getByPlaceholderText("Search articles");

    await user.clear(input);

    expect(screen.getByRole("button", { name: "Search" })).toBeDisabled();
  });
});
