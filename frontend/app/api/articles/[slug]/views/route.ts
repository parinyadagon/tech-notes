import { NextResponse, type NextRequest } from "next/server";

import { recordArticleView } from "@/lib/api.server";

export async function POST(request: NextRequest, { params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const forwardedFor = request.headers.get("x-forwarded-for") ?? request.headers.get("x-real-ip") ?? "";
  const userAgent = request.headers.get("user-agent") ?? "";

  try {
    const result = await recordArticleView(slug, {
      ...(forwardedFor ? { "X-Forwarded-For": forwardedFor } : {}),
      ...(userAgent ? { "User-Agent": userAgent } : {}),
    });
    return NextResponse.json({ data: result });
  } catch {
    return NextResponse.json({ message: "Unable to record article view" }, { status: 502 });
  }
}
