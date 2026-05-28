import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { ArticleContent } from "@/components/post-content";

describe("ArticleContent", () => {
  it("renders safe markdown and basic inline HTML", () => {
    render(<ArticleContent source={"# Hello\n\n<strong>Important</strong> text"} />);

    expect(screen.getByRole("heading", { name: "Hello" })).toBeInTheDocument();
    expect(screen.getByText("Important")).toBeInTheDocument();
  });

  it("removes executable HTML from article content", () => {
    const { container } = render(
      <ArticleContent source={'<script>alert("x")</script><img src="x" onerror="alert(1)" /><a href="javascript:alert(1)">bad</a>'} />,
    );

    expect(container.querySelector("script")).not.toBeInTheDocument();
    expect(container.querySelector("[onerror]")).not.toBeInTheDocument();
    expect(container.querySelector("a")?.getAttribute("href") ?? "").not.toContain("javascript:");
  });

  it("renders fenced code blocks with a language label and copy button", () => {
    render(<ArticleContent source={"```ts\nconst value = 1;\n```"} />);

    expect(screen.getByText("ts")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Copy code" })).toBeInTheDocument();
    expect(document.querySelector("pre code")).toHaveTextContent("const value = 1;");
    expect(document.querySelector(".hljs-keyword")).toHaveTextContent("const");
  });
});
