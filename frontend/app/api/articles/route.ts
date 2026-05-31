import { NextResponse, type NextRequest } from "next/server";

import { getArticles } from "@/lib/api.server";

export async function GET(request: NextRequest) {
  const { searchParams } = request.nextUrl;
  const page = Math.max(1, Number(searchParams.get("page") ?? "1") || 1);
  const limit = Math.max(1, Number(searchParams.get("limit") ?? "10") || 10);
  const tag = searchParams.get("tag")?.trim() || undefined;
  const search = searchParams.get("search")?.trim() || undefined;

  try {
    const articles = await getArticles(page, limit, tag, search);
    return NextResponse.json(articles);
  } catch {
    return NextResponse.json({ message: "Unable to load articles" }, { status: 502 });
  }
}
