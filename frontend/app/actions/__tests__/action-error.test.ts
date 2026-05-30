import { describe, expect, it, vi } from "vitest";

vi.mock("@/lib/api.server", () => {
  class ApiError extends Error {
    status: number;
    constructor(status: number, message: string) {
      super(message);
      this.name = "ApiError";
      this.status = status;
    }
  }
  return { ApiError };
});

import { publicActionError } from "@/app/actions/action-error";
import { ApiError } from "@/lib/api.server";

describe("publicActionError", () => {
  it("keeps user-correctable API messages", () => {
    expect(publicActionError(new ApiError(400, "Title is required."), "Failed to save.")).toBe("Title is required.");
  });

  it("replaces server failures with a safe fallback", () => {
    expect(publicActionError(new ApiError(500, "database connection string: secret"), "Failed to save.")).toBe("Failed to save.");
  });

  it("replaces unknown errors with a safe fallback", () => {
    expect(publicActionError(new Error("fetch failed"), "Failed to save.")).toBe("Failed to save.");
  });
});
