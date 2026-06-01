"use server";

import { cookies } from "next/headers";
import type { ActionToast } from "@/lib/action-toast";

const ACTION_TOAST_COOKIE = "blog-action-toast";

export async function setActionToast(toast: ActionToast) {
  try {
    const cookieStore = await cookies();
    cookieStore.set(ACTION_TOAST_COOKIE, encodeURIComponent(JSON.stringify(toast)), {
      path: "/",
      maxAge: 60,
      sameSite: "lax",
    });
  } catch {
    // Unit tests may call server actions outside a Next.js request scope.
  }
}
