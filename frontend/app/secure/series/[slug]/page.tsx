import Link from "next/link";
import { notFound } from "next/navigation";
import { ArrowLeft } from "lucide-react";
import { getSecureSeries } from "@/lib/api.server";
import { SeriesArticleList } from "../_components/series-article-list";
import { AddArticleToSeries } from "../_components/add-article-to-series";

export default async function ManageSeriesPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;

  let series;
  try {
    series = await getSecureSeries(slug);
  } catch {
    notFound();
  }

  // Articles already in this series (with id for dnd-kit)
  const seriesArticles = (series.articles ?? []).map((a) => ({
    id: a.id,
    slug: a.slug,
    title: a.title,
  }));

  const excludeSlugs = seriesArticles.map((a) => a.slug);

  return (
    <section>
      <Link
        href="/secure/series"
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
        <AddArticleToSeries seriesSlug={slug} nextPosition={seriesArticles.length + 1} excludeSlugs={excludeSlugs} />
      </div>
    </section>
  );
}
