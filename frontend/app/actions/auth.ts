"use server";

import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { loginRaw, logoutRaw, ApiError } from "@/lib/api.server";

// ---------------------------------------------------------------------------
// Login
// ---------------------------------------------------------------------------

export type LoginState = { error?: string };

export async function loginAction(_prev: LoginState, formData: FormData): Promise<LoginState> {
  const email = String(formData.get("email") ?? "").trim();
  const password = String(formData.get("password") ?? "");

  if (!email || !password) {
    return { error: "Email and password are required." };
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
          sameSite: "lax",
          path: "/",
          ...(expiresMatch ? { expires: new Date(expiresMatch[1]) } : {}),
        });
      }
    }
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) {
      return { error: "Invalid email or password." };
    }
    return { error: "Something went wrong. Please try again." };
  }

  redirect("/admin");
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
  redirect("/login");
}
