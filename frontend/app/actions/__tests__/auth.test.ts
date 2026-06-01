import { describe, it, expect, vi, beforeEach } from "vitest";

// Must mock next/navigation and next/headers before importing loginAction
vi.mock("next/navigation", () => ({
  redirect: vi.fn(),
}));

const mockCookieSet = vi.fn();
vi.mock("next/headers", () => ({
  cookies: vi.fn(() => Promise.resolve({ set: mockCookieSet })),
}));

// Mirror the real ApiError shape: constructor(status, message)
vi.mock("@/lib/api.server", () => {
  class ApiError extends Error {
    status: number;
    constructor(status: number, message: string) {
      super(message);
      this.name = "ApiError";
      this.status = status;
    }
  }
  return { loginRaw: vi.fn(), ApiError };
});

import { loginAction } from "@/app/actions/auth";
import { redirect } from "next/navigation";
import { loginRaw, ApiError } from "@/lib/api.server";

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------
function makeFormData(fields: Record<string, string>): FormData {
  const fd = new FormData();
  Object.entries(fields).forEach(([k, v]) => fd.append(k, v));
  return fd;
}

const VALID = { email: "user@example.com", password: "password123" };

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------
describe("loginAction", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  // ── Validation ────────────────────────────────────────────────────────────
  describe("validation", () => {
    it("returns email error when email is empty", async () => {
      const result = await loginAction({}, makeFormData({ email: "", password: "password123" }));
      expect(result.fields?.email).toBe("Email is required.");
    });

    it("returns email error when email format is invalid", async () => {
      const result = await loginAction({}, makeFormData({ email: "not-an-email", password: "password123" }));
      expect(result.fields?.email).toBe("Please enter a valid email address.");
    });

    it("returns password error when password is empty", async () => {
      const result = await loginAction({}, makeFormData({ email: VALID.email, password: "" }));
      expect(result.fields?.password).toBe("Password is required.");
    });

    it("returns password error when password is shorter than 8 characters", async () => {
      const result = await loginAction({}, makeFormData({ email: VALID.email, password: "abc" }));
      expect(result.fields?.password).toBe("Password must be at least 8 characters.");
    });

    it("returns both field errors when both fields are empty", async () => {
      const result = await loginAction({}, makeFormData({ email: "", password: "" }));
      expect(result.fields?.email).toBeTruthy();
      expect(result.fields?.password).toBeTruthy();
    });

    it("preserves entered email value on validation failure", async () => {
      const result = await loginAction({}, makeFormData({ email: "bad-email", password: "" }));
      expect(result.email).toBe("bad-email");
    });

    it("does not call the API when validation fails", async () => {
      await loginAction({}, makeFormData({ email: "", password: "" }));
      expect(loginRaw).not.toHaveBeenCalled();
    });
  });

  // ── Successful login ──────────────────────────────────────────────────────
  describe("successful login", () => {
    it("calls redirect to /secure on success", async () => {
      vi.mocked(loginRaw).mockResolvedValue({ user: {} as never, setCookie: null });
      await loginAction({}, makeFormData(VALID));
      expect(redirect).toHaveBeenCalledWith("/secure");
    });

    it("sets session_id cookie when Set-Cookie header is present", async () => {
      vi.mocked(loginRaw).mockResolvedValue({
        user: {} as never,
        setCookie: "session_id=abc123; Path=/; HttpOnly; Expires=Thu, 01 Jan 2099 00:00:00 GMT",
      });
      await loginAction({}, makeFormData(VALID));
      expect(mockCookieSet).toHaveBeenCalledWith(
        "session_id",
        "abc123",
        expect.objectContaining({ httpOnly: true, secure: true, sameSite: "lax", path: "/" }),
      );
    });

    it("does not set a cookie when setCookie is null", async () => {
      vi.mocked(loginRaw).mockResolvedValue({ user: {} as never, setCookie: null });
      await loginAction({}, makeFormData(VALID));
      expect(mockCookieSet).not.toHaveBeenCalledWith("session_id", expect.any(String), expect.any(Object));
    });
  });

  // ── API errors ────────────────────────────────────────────────────────────
  describe("API errors", () => {
    it("returns friendly message instead of raw 'Unauthorized' on 401", async () => {
      vi.mocked(loginRaw).mockRejectedValue(new ApiError(401, "Unauthorized"));
      const result = await loginAction({}, makeFormData(VALID));
      expect(result.general).toBe("Invalid email or password.");
    });

    it("returns a safe message instead of raw backend details on server errors", async () => {
      vi.mocked(loginRaw).mockRejectedValue(new ApiError(500, "database connection string: secret"));
      const result = await loginAction({}, makeFormData(VALID));
      expect(result.general).toBe("Unable to sign in right now. Please try again.");
      expect(result.general).not.toContain("database");
      expect(result.general).not.toContain("secret");
    });

    it("maps 400 error containing 'email' keyword to fields.email", async () => {
      vi.mocked(loginRaw).mockRejectedValue(new ApiError(400, "Email not found"));
      const result = await loginAction({}, makeFormData(VALID));
      expect(result.fields?.email).toBe("Email not found");
    });

    it("maps 400 error containing 'password' keyword to fields.password", async () => {
      vi.mocked(loginRaw).mockRejectedValue(new ApiError(400, "Password is incorrect"));
      const result = await loginAction({}, makeFormData(VALID));
      expect(result.fields?.password).toBe("Password is incorrect");
    });

    it("returns connection error message on unknown/network error", async () => {
      vi.mocked(loginRaw).mockRejectedValue(new Error("fetch failed"));
      const result = await loginAction({}, makeFormData(VALID));
      expect(result.general).toBe("Unable to connect. Please check your connection and try again.");
    });

    it("preserves entered email value on API error", async () => {
      vi.mocked(loginRaw).mockRejectedValue(new ApiError(500, "Server error"));
      const result = await loginAction({}, makeFormData(VALID));
      expect(result.email).toBe(VALID.email);
    });
  });
});
