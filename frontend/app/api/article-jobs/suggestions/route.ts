import { cookies } from "next/headers";
import { NextResponse, type NextRequest } from "next/server";

const API_URL = process.env.API_URL ?? "http://localhost:8080";

export const runtime = "nodejs";
export const maxDuration = 60;

async function sessionCookieHeader() {
  const sessionId = (await cookies()).get("session_id")?.value;
  return sessionId ? `session_id=${sessionId}` : "";
}

export async function POST(request: NextRequest) {
  const cookie = await sessionCookieHeader();

  if (!cookie) {
    return NextResponse.json({ message: "authentication required" }, { status: 401 });
  }

  const body = await request.text();
  const res = await fetch(`${API_URL}/api/article-jobs/suggestions`, {
    method: "POST",
    headers: {
      Accept: "application/json",
      "Content-Type": "application/json",
      Cookie: cookie,
    },
    body,
    cache: "no-store",
    signal: request.signal,
  });

  const responseBody = await res.text();
  return new NextResponse(responseBody, {
    status: res.status,
    headers: {
      "Content-Type": res.headers.get("Content-Type") ?? "application/json",
      "Cache-Control": "no-store",
    },
  });
}
