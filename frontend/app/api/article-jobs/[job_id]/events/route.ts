import { cookies } from "next/headers";
import { NextResponse, type NextRequest } from "next/server";

const API_URL = process.env.API_URL ?? "http://localhost:8080";

async function sessionCookieHeader() {
  const sessionId = (await cookies()).get("session_id")?.value;
  return sessionId ? `session_id=${sessionId}` : "";
}

export async function GET(request: NextRequest, { params }: { params: Promise<{ job_id: string }> }) {
  const { job_id: jobId } = await params;
  const cookie = await sessionCookieHeader();

  if (!cookie) {
    return NextResponse.json({ message: "authentication required" }, { status: 401 });
  }

  const res = await fetch(`${API_URL}/api/article-jobs/${encodeURIComponent(jobId)}/events`, {
    headers: {
      Accept: "text/event-stream",
      Cookie: cookie,
    },
    cache: "no-store",
    signal: request.signal,
  });

  if (!res.ok || !res.body) {
    const message = await res.text().catch(() => "Unable to connect to article job events");
    return NextResponse.json({ message: message || "Unable to connect to article job events" }, { status: res.status || 502 });
  }

  return new Response(res.body, {
    status: res.status,
    headers: {
      "Content-Type": "text/event-stream",
      "Cache-Control": "no-cache, no-transform",
      Connection: "keep-alive",
    },
  });
}
