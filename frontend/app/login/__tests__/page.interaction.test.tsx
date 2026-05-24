/**
 * Interaction tests for LoginPage.
 *
 * These tests exercise the full client→action→UI pipeline:
 *   userEvent (fills form) → loginAction (mocked infra) → useActionState (real) → DOM update
 *
 * Unlike page.test.tsx (which mocks useActionState to test rendering in
 * isolation), these tests let React drive state updates so we can verify
 * that the UI reacts correctly after form submission.
 */
import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

// ── Mock infrastructure dependencies ──────────────────────────────────────
vi.mock("next/navigation", () => ({ redirect: vi.fn() }));

const mockCookieSet = vi.fn();
vi.mock("next/headers", () => ({
  cookies: vi.fn(() => Promise.resolve({ set: mockCookieSet })),
}));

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

// ── Imports (after mocks are hoisted) ─────────────────────────────────────
import LoginPage from "@/app/login/page";
import { loginRaw, ApiError } from "@/lib/api.server";

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------
async function fillAndSubmit(email: string, password: string) {
  const user = userEvent.setup();
  if (email) await user.type(screen.getByLabelText(/email/i), email);
  if (password) await user.type(screen.getByLabelText(/password/i), password);
  await user.click(screen.getByRole("button", { name: /sign in/i }));
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------
describe("LoginPage – user interactions", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    render(<LoginPage />);
  });

  // ── Client-side validation ───────────────────────────────────────────────
  describe("client-side validation (no API call)", () => {
    it("shows email-required error without calling the API", async () => {
      await fillAndSubmit("", "password123");
      expect(loginRaw).not.toHaveBeenCalled();
      expect(screen.getByText("Email is required.")).toBeInTheDocument();
    });

    // Note: invalid email *format* (e.g. "not-an-email") is caught by the
    // browser's HTML5 constraint validation on <input type="email"> before
    // the submit event fires, so loginAction is never reached in that case.
    // That path is covered by the loginAction unit tests in auth.test.ts.

    it("shows password-required error without calling the API", async () => {
      await fillAndSubmit("user@example.com", "");
      expect(loginRaw).not.toHaveBeenCalled();
      expect(screen.getByText("Password is required.")).toBeInTheDocument();
    });

    it("shows short-password error without calling the API", async () => {
      await fillAndSubmit("user@example.com", "abc");
      expect(loginRaw).not.toHaveBeenCalled();
      expect(screen.getByText("Password must be at least 8 characters.")).toBeInTheDocument();
    });
  });

  // ── Wrong credentials ────────────────────────────────────────────────────
  describe("wrong credentials (401)", () => {
    it("shows friendly error – NOT raw 'Unauthorized'", async () => {
      vi.mocked(loginRaw).mockRejectedValue(new ApiError(401, "Unauthorized"));
      await fillAndSubmit("wrong@example.com", "wrongpassword");
      await waitFor(() =>
        expect(screen.getByText("Invalid email or password.")).toBeInTheDocument(),
      );
      expect(screen.queryByText("Unauthorized")).not.toBeInTheDocument();
    });

    it("pre-fills the email field after a failed login so the user can correct it", async () => {
      vi.mocked(loginRaw).mockRejectedValue(new ApiError(401, "Unauthorized"));
      await fillAndSubmit("user@example.com", "wrongpassword");
      await waitFor(() =>
        expect(screen.getByLabelText(/email/i)).toHaveValue("user@example.com"),
      );
    });
  });

  // ── Other API / network errors ───────────────────────────────────────────
  describe("network / server errors", () => {
    it("shows connection error on network failure", async () => {
      vi.mocked(loginRaw).mockRejectedValue(new Error("fetch failed"));
      await fillAndSubmit("user@example.com", "password123");
      await waitFor(() =>
        expect(screen.getByText(/unable to connect/i)).toBeInTheDocument(),
      );
    });
  });
  // Note: the redirect-to-/admin behaviour after a successful login is covered
  // by the loginAction unit tests in auth.test.ts. Testing it here would
  // require the redirect mock to throw (as Next.js does in production), which
  // causes React to surface an unhandled error in the jsdom environment.
});
