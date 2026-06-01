"use client";

import { useEffect } from "react";
import { usePathname } from "next/navigation";
import { toast } from "sonner";
import type { ActionToast } from "@/lib/action-toast";

const ACTION_TOAST_COOKIE = "blog-action-toast";

function readCookie(name: string) {
  return document.cookie
    .split("; ")
    .find((item) => item.startsWith(`${name}=`))
    ?.slice(name.length + 1);
}

function clearCookie(name: string) {
  document.cookie = `${name}=; path=/; max-age=0; samesite=lax`;
}

export function ActionToastListener() {
  const pathname = usePathname();

  useEffect(() => {
    const raw = readCookie(ACTION_TOAST_COOKIE);
    if (!raw) return;

    clearCookie(ACTION_TOAST_COOKIE);

    try {
      const payload = JSON.parse(decodeURIComponent(raw)) as ActionToast;
      toast[payload.type](payload.message, payload.description ? { description: payload.description } : undefined);
    } catch {
      // Ignore malformed toast cookies.
    }
  }, [pathname]);

  return null;
}
