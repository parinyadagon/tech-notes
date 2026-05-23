import type { MetadataRoute } from "next";
import { getArticles } from "@/lib/api.server";
import { SITE_URL } from "@/lib/config";

const BASE = SITE_URL;

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const { data: articlesRaw } = await getArticles(1, 9999);
  const articles = articlesRaw ?? [];

  const articleUrls: MetadataRoute.Sitemap = articles.map((article) => ({
    url: `${BASE}/articles/${article.slug}`,
    lastModified: new Date(article.updated_at),
    changeFrequency: "monthly",
    priority: 0.8,
  }));

  return [
    {
      url: BASE,
      lastModified: new Date(),
      changeFrequency: "weekly",
      priority: 1,
    },
    {
      url: `${BASE}/about`,
      lastModified: new Date(),
      changeFrequency: "monthly",
      priority: 0.5,
    },
    {
      url: `${BASE}/projects`,
      lastModified: new Date(),
      changeFrequency: "monthly",
      priority: 0.7,
    },
    ...articleUrls,
  ];
}
