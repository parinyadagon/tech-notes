import Link from "next/link";
import { notFound } from "next/navigation";
import { ArrowLeft } from "lucide-react";
import { getSeries, getAdminArticles } from "@/lib/api.server";
import { SeriesArticleList } from "../_components/series-article-list";
import { AddArticleToSeries } from "../_components/add-article-to-series";

export default async function ManageSeriesPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;

  let series;
  try {
    series = await getSeries(slug);
  } catch {
    notFound();
  }

  const { data: allArticlesRaw } = await getAdminArticles(1, 500);
  const allArticles = allArticlesRaw ?? [];

  const seriesArticleSlugs = new Set((series.articles ?? []).map((a) => a.slug));

  // Articles already in this series (with id for dnd-kit)
  const seriesArticles = (series.articles ?? []).map((a) => ({
    id: a.id,
    slug: a.slug,
    title: a.title,
  }));

  // Articles not yet in this series (available to add)
  const available = allArticles.filter((a) => !seriesArticleSlugs.has(a.slug)).map((a) => ({ slug: a.slug, title: a.title }));

  return (
    <section>
      <Link
        href="/admin/series"
        className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground hover:text-foreground">
        <ArrowLeft size={12} /> Back to series
      </Link>

      <div className="mt-4">
        <h2 className="text-lg font-medium text-foreground">{series.title}</h2>
        {series.description && <p className="mt-1 text-sm text-muted-foreground">{series.description}</p>}
      </div>

      <div className="mt-8">
        <p className="mb-3 text-xs font-medium uppercase tracking-wider text-muted-foreground">Articles — drag to reorder</p>
        <SeriesArticleList key={seriesArticles.map((a) => a.id).join(",")} initialArticles={seriesArticles} seriesSlug={slug} />
        <AddArticleToSeries seriesSlug={slug} available={available} nextPosition={seriesArticles.length + 1} />
      </div>
    </section>
  );
}
