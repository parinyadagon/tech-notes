import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen } from "@testing-library/react";
import * as React from "react";

// loginAction is a server action – mock it so the page can import without
// triggering any "use server" / Next.js runtime requirements.
vi.mock("@/app/actions/auth", () => ({
  loginAction: vi.fn(),
}));

// Replace useActionState with a controllable mock while keeping all other
// React exports intact.
vi.mock("react", async (importOriginal) => {
  const actual = await importOriginal<typeof import("react")>();
  return { ...actual, useActionState: vi.fn() };
});

import LoginPage from "@/app/login/page";

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------
const noop = vi.fn();

function setActionState(state: Record<string, unknown>, pending = false): void {
  vi.mocked(React.useActionState).mockReturnValue([state, noop, pending] as never);
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------
describe("LoginPage", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    setActionState({}); // default: empty state, not pending
  });

  // ── Structure ─────────────────────────────────────────────────────────────
  describe("page structure", () => {
    it("renders the 'Sign in' heading", () => {
      render(<LoginPage />);
      expect(screen.getByRole("heading", { name: /sign in/i })).toBeInTheDocument();
    });

    it("renders the 'Secure' label above the heading", () => {
      render(<LoginPage />);
      expect(screen.getByText(/secure/i)).toBeInTheDocument();
    });

    it("renders an email input", () => {
      render(<LoginPage />);
      expect(screen.getByLabelText(/email/i)).toBeInTheDocument();
    });

    it("renders a password input", () => {
      render(<LoginPage />);
      expect(screen.getByLabelText(/password/i)).toBeInTheDocument();
    });

    it("renders a submit button with 'Sign in' text", () => {
      render(<LoginPage />);
      expect(screen.getByRole("button", { name: /sign in/i })).toBeInTheDocument();
    });

    it("submit button is enabled when not pending", () => {
      render(<LoginPage />);
      expect(screen.getByRole("button")).toBeEnabled();
    });
  });

  // ── Field errors ──────────────────────────────────────────────────────────
  describe("field validation errors", () => {
    it("displays email field error message", () => {
      setActionState({ fields: { email: "Email is required." } });
      render(<LoginPage />);
      expect(screen.getByText("Email is required.")).toBeInTheDocument();
    });

    it("associates email error with the email field via aria-describedby", () => {
      setActionState({ fields: { email: "Email is required." } });
      render(<LoginPage />);
      const emailInput = screen.getByLabelText(/email/i);
      expect(emailInput).toHaveAttribute("aria-describedby", "email-error");
    });

    it("displays password field error message", () => {
      setActionState({ fields: { password: "Password is required." } });
      render(<LoginPage />);
      expect(screen.getByText("Password is required.")).toBeInTheDocument();
    });

    it("associates password error with the password field via aria-describedby", () => {
      setActionState({ fields: { password: "Password is required." } });
      render(<LoginPage />);
      const passwordInput = screen.getByLabelText(/password/i);
      expect(passwordInput).toHaveAttribute("aria-describedby", "password-error");
    });

    it("does not render email error element when there is no email error", () => {
      render(<LoginPage />);
      expect(screen.queryByText("Email is required.")).not.toBeInTheDocument();
    });
  });

  // ── General error ─────────────────────────────────────────────────────────
  describe("general error", () => {
    it("displays a general error banner when state.general is set", () => {
      setActionState({ general: "Invalid credentials." });
      render(<LoginPage />);
      expect(screen.getByText("Invalid credentials.")).toBeInTheDocument();
    });

    it("does not render the general error banner when state.general is absent", () => {
      render(<LoginPage />);
      expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    });
  });

  // ── Pending state ─────────────────────────────────────────────────────────
  describe("pending / loading state", () => {
    it("disables the submit button while pending", () => {
      setActionState({}, true);
      render(<LoginPage />);
      expect(screen.getByRole("button")).toBeDisabled();
    });

    it("changes button text to 'Signing in…' while pending", () => {
      setActionState({}, true);
      render(<LoginPage />);
      expect(screen.getByRole("button")).toHaveTextContent(/signing in/i);
    });
  });

  // ── Prefill ───────────────────────────────────────────────────────────────
  describe("email prefill", () => {
    it("pre-fills email input with state.email on error round-trip", () => {
      setActionState({ email: "user@example.com" });
      render(<LoginPage />);
      expect(screen.getByLabelText(/email/i)).toHaveValue("user@example.com");
    });
  });
});
