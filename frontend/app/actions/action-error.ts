import { ApiError } from "@/lib/api.server";

export function publicActionError(err: unknown, fallback: string): string {
  if (!(err instanceof ApiError)) {
    return fallback;
  }
  if (err.status >= 500) {
    return fallback;
  }
  return err.message;
}
