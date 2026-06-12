import { notFound } from "next/navigation";
import { ApiError, getArticleJobByArticleSlug, getSecureArticle } from "@/lib/api.server";
import type { ArticleJob } from "@/lib/api.server";
import { EditArticleForm } from "../_components/edit-post-form";

export default async function EditArticlePage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  let article;
  try {
    article = await getSecureArticle(slug);
  } catch {
    notFound();
  }

  let generatorJob: ArticleJob | null = null;
  try {
    generatorJob = await getArticleJobByArticleSlug(article.slug);
  } catch (err) {
    if (!(err instanceof ApiError && (err.status === 404 || err.status === 503))) {
      throw err;
    }
  }

  return <EditArticleForm article={article} generatorJob={generatorJob} />;
}
