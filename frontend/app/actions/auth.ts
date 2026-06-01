"use server";

import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { loginRaw, logoutRaw, ApiError } from "@/lib/api.server";
import { setActionToast } from "@/lib/action-toast.server";

// ---------------------------------------------------------------------------
// Login
// ---------------------------------------------------------------------------

export type LoginState = {
  fields?: { email?: string; password?: string };
  general?: string;
  email?: string;
};

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export async function loginAction(_prev: LoginState, formData: FormData): Promise<LoginState> {
  const email = String(formData.get("email") ?? "").trim();
  const password = String(formData.get("password") ?? "");

  // Client-side field validation
  const fields: LoginState["fields"] = {};
  if (!email) {
    fields.email = "Email is required.";
  } else if (!EMAIL_RE.test(email)) {
    fields.email = "Please enter a valid email address.";
  }
  if (!password) {
    fields.password = "Password is required.";
  } else if (password.length < 8) {
    fields.password = "Password must be at least 8 characters.";
  }
  if (fields.email || fields.password) {
    return { fields, email };
  }

  try {
    const { setCookie } = await loginRaw({ email, password });

    if (setCookie) {
      // Parse session_id value and expiry from the Go Set-Cookie header and
      // replicate it as an HttpOnly cookie on the Next.js response.
      const cookieStore = await cookies();
      const idMatch = setCookie.match(/session_id=([^;]+)/);
      const expiresMatch = setCookie.match(/[Ee]xpires=([^;]+)/);

      if (idMatch) {
        cookieStore.set("session_id", idMatch[1], {
          httpOnly: true,
          secure: true,
          sameSite: "lax",
          path: "/",
          ...(expiresMatch ? { expires: new Date(expiresMatch[1]) } : {}),
        });
      }
    }
  } catch (err) {
    if (err instanceof ApiError) {
      const msg = err.message;
      // For validation errors (400), detect which field the message belongs to
      if (err.status === 400) {
        if (/email/i.test(msg)) return { fields: { email: msg }, email };
        if (/password/i.test(msg)) return { fields: { password: msg }, email };
      }
      // Wrong credentials — avoid leaking the raw "Unauthorized" backend message
      if (err.status === 401) {
        return { general: "Invalid email or password.", email };
      }
      return { general: "Unable to sign in right now. Please try again.", email };
    }
    // Network / unknown error
    return { general: "Unable to connect. Please check your connection and try again.", email };
  }

  await setActionToast({ type: "success", message: "Signed in" });
  redirect("/secure");
}

// ---------------------------------------------------------------------------
// Logout
// ---------------------------------------------------------------------------

export async function logoutAction(): Promise<void> {
  try {
    await logoutRaw();
  } catch {
    // best-effort — always clear the cookie
  }
  const cookieStore = await cookies();
  cookieStore.delete("session_id");
  await setActionToast({ type: "info", message: "Signed out" });
  redirect("/login");
}
