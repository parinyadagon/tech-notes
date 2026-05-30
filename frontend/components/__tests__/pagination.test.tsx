import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { Pagination } from "@/components/pagination";

describe("Pagination", () => {
  it("preserves search query when linking to another page", () => {
    render(<Pagination currentPage={2} totalPages={4} to="/" query={{ search: "systems" }} />);

    expect(screen.getByRole("link", { name: /prev/i })).toHaveAttribute("href", "/?search=systems");
    expect(screen.getByRole("link", { name: "3" })).toHaveAttribute("href", "/?page=3&search=systems");
    expect(screen.getByRole("link", { name: /next/i })).toHaveAttribute("href", "/?page=3&search=systems");
  });

  it("omits page=1 while preserving other query params", () => {
    render(<Pagination currentPage={1} totalPages={3} to="/" query={{ search: "go" }} />);

    expect(screen.getByRole("link", { name: "1" })).toHaveAttribute("href", "/?search=go");
    expect(screen.getByRole("link", { name: "2" })).toHaveAttribute("href", "/?page=2&search=go");
  });

  it("does not render when there is only one page", () => {
    const { container } = render(<Pagination currentPage={1} totalPages={1} to="/" />);

    expect(container).toBeEmptyDOMElement();
  });
});
