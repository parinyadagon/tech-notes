import { cookies } from "next/headers";
import { NextResponse, type NextRequest } from "next/server";

const API_URL = process.env.API_URL ?? "http://localhost:8080";

async function sessionCookieHeader() {
  const sessionId = (await cookies()).get("session_id")?.value;
  return sessionId ? `session_id=${sessionId}` : "";
}

export async function POST(request: NextRequest, { params }: { params: Promise<{ job_id: string }> }) {
  const { job_id: jobId } = await params;
  const cookie = await sessionCookieHeader();

  if (!cookie) {
    return NextResponse.json({ message: "authentication required" }, { status: 401 });
  }

  const res = await fetch(`${API_URL}/api/article-jobs/${encodeURIComponent(jobId)}/cancel`, {
    method: "POST",
    headers: {
      Accept: "application/json",
      Cookie: cookie,
    },
    cache: "no-store",
    signal: request.signal,
  });

  const body = await res.text();
  return new NextResponse(body, {
    status: res.status,
    headers: {
      "Content-Type": res.headers.get("Content-Type") ?? "application/json",
      "Cache-Control": "no-store",
    },
  });
}
