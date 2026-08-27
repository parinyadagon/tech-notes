import { notFound } from "next/navigation";
import { getSecureArticle } from "@/lib/api.server";
import { EditArticleForm } from "../_components/edit-post-form";

export default async function EditArticlePage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  let article;
  try {
    article = await getSecureArticle(slug);
  } catch {
    notFound();
  }
  return <EditArticleForm article={article} />;
}
