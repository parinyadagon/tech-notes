import type { MetadataRoute } from "next";
import { getArticles, getSeriesList } from "@/lib/api.server";
import { SITE_URL } from "@/lib/config";

const BASE = SITE_URL;

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const [articles, seriesList] = await Promise.all([
    getArticles(1, 9999)
      .then(({ data }) => data ?? [])
      .catch(() => []),
    getSeriesList().catch(() => []),
  ]);

  const articleUrls: MetadataRoute.Sitemap = articles.map((article) => ({
    url: `${BASE}/articles/${article.slug}`,
    lastModified: new Date(article.updated_at),
    changeFrequency: "monthly",
    priority: 0.8,
  }));

  const seriesUrls: MetadataRoute.Sitemap = seriesList.map((series) => ({
    url: `${BASE}/series/${series.slug}`,
    lastModified: new Date(series.updated_at),
    changeFrequency: "monthly",
    priority: 0.7,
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
    {
      url: `${BASE}/series`,
      lastModified: new Date(),
      changeFrequency: "weekly",
      priority: 0.7,
    },
    ...seriesUrls,
    ...articleUrls,
  ];
}
