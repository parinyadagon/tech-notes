import { notFound } from "next/navigation";
import { getArticle } from "@/lib/api.server";
import { EditArticleForm } from "../_components/edit-post-form";

export default async function EditArticlePage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  let article;
  try {
    article = await getArticle(slug);
  } catch {
    notFound();
  }
  return <EditArticleForm article={article} />;
}
