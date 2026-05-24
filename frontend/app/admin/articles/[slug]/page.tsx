import { notFound } from "next/navigation";
import { getArticle, getSeriesList } from "@/lib/api.server";
import { EditArticleForm } from "../_components/edit-post-form";

export default async function EditArticlePage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  let article;
  try {
    article = await getArticle(slug);
  } catch {
    notFound();
  }
  const seriesList = await getSeriesList().catch(() => []);
  return <EditArticleForm article={article} seriesList={seriesList} />;
}
