import type { MetadataRoute } from "next";
import { getPosts } from "@/lib/api.server";
import { SITE_URL } from "@/lib/config";

const BASE = SITE_URL;

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const { data: postsRaw } = await getPosts(1, 9999);
  const posts = postsRaw ?? [];

  const postUrls: MetadataRoute.Sitemap = posts.map((post) => ({
    url: `${BASE}/posts/${post.slug}`,
    lastModified: new Date(post.updated_at),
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
    ...postUrls,
  ];
}
