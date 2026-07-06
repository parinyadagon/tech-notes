import type { Article } from "@/lib/api.server";

export const SITE_NAME = "Tech Notes by Parinya";
export const SITE_ALTERNATE_NAME = "Tech Notes";
export const SITE_LANGUAGE = "th";
export const SITE_LOCALE = "th_TH";
export const DEFAULT_AUTHOR_NAME = "Parinya";

export function getArticleAuthorName(article: Article) {
  return article.author?.username ?? DEFAULT_AUTHOR_NAME;
}

export function getArticleKeywords(article: Article) {
  return article.seo_keywords.length > 0 ? article.seo_keywords : article.tags.map((tag) => tag.name);
}
