import Link from "next/link";
import { notFound } from "next/navigation";
import type { Metadata } from "next";
import { ArrowLeft, ArrowRight } from "lucide-react";
import { SiteShell } from "@/components/site-shell";
import { PostContent } from "@/components/post-content";
import { ReadingProgress } from "@/components/reading-progress";
import { getPost, getPosts, type Post } from "@/lib/api.server";
import { SITE_URL } from "@/lib/config";
import { ShareButtons } from "@/components/share-buttons";

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const { slug } = await params;
  try {
    const post = await getPost(slug);
    return {
      title: post.title,
      description: post.description,
      alternates: { canonical: `/posts/${slug}` },
      openGraph: {
        type: "article",
        title: post.title,
        description: post.description,
        url: `/posts/${slug}`,
        publishedTime: post.date,
        authors: [SITE_URL],
        tags: post.tags.map((t) => t.name),
        images: [{ url: `/posts/${slug}/opengraph-image`, width: 1200, height: 630, alt: post.title }],
      },
      twitter: {
        card: "summary_large_image",
        title: post.title,
        description: post.description,
        images: [`/posts/${slug}/opengraph-image`],
      },
    };
  } catch {
    return { title: "Post Not Found" };
  }
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("en-US", { month: "short", day: "2-digit", year: "numeric" });
}

function findSiblings(all: Post[], slug: string) {
  const sorted = [...all].sort((a, b) => (a.date < b.date ? 1 : -1));
  const idx = sorted.findIndex((a) => a.slug === slug);
  return {
    previous: idx < sorted.length - 1 ? sorted[idx + 1] : null,
    next: idx > 0 ? sorted[idx - 1] : null,
  };
}

export default async function PostPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  let post: Post;
  try {
    post = await getPost(slug);
  } catch {
    notFound();
  }
  const { data: allRaw } = await getPosts(1, 1000);
  const all = allRaw ?? [];
  const { previous, next } = findSiblings(all, slug);

  return (
    <SiteShell>
      <ReadingProgress />
      <article className="mx-auto max-w-3xl px-4 sm:px-6 pt-12 pb-16">
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{
            __html: JSON.stringify({
              "@context": "https://schema.org",
              "@type": "BlogPosting",
              headline: post.title,
              description: post.description,
              datePublished: post.date,
              url: `${SITE_URL}/posts/${post.slug}`,
              author: { "@type": "Person", name: "Tech Notes" },
              keywords: post.tags.map((t) => t.name).join(", "),
            }),
          }}
        />
        <Link
          href="/"
          className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground transition-colors hover:text-foreground">
          <ArrowLeft size={12} /> Back to all posts
        </Link>
        <header className="mt-10 mb-10">
          <div className="flex items-center gap-3 font-mono text-xs uppercase tracking-wider text-muted-foreground">
            <time dateTime={post.date}>{formatDate(post.date)}</time>
            <span className="text-border">·</span>
            <span>{post.reading_time}</span>
          </div>
          <h1 className="mt-4 text-3xl sm:text-4xl font-semibold leading-tight tracking-tight text-foreground">{post.title}</h1>
          <p className="mt-4 text-lg leading-relaxed text-muted-foreground">{post.description}</p>
          {post.tags && post.tags.length > 0 && (
            <div className="mt-4 flex flex-wrap gap-1.5">
              {post.tags.map((tag) => (
                <span
                  key={tag.id}
                  className="inline-block rounded-full border border-border px-2.5 py-0.5 font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                  {tag.name}
                </span>
              ))}
            </div>
          )}
        </header>
        <PostContent source={post.content} />
        <ShareButtons url={`${SITE_URL}/posts/${post.slug}`} title={post.title} />
        <nav aria-label="Post navigation" className="mt-16 grid grid-cols-1 gap-3 border-t border-border pt-8 sm:grid-cols-2 sm:gap-6">
          {previous ? (
            <Link
              href={"/posts/" + previous.slug}
              className="group flex flex-col gap-2 rounded-md border border-border p-5 transition-colors hover:bg-accent sm:items-start">
              <span className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground">
                <ArrowLeft size={12} /> Previous
              </span>
              <span className="text-sm font-medium leading-snug text-foreground">{previous.title}</span>
              <time dateTime={previous.date} className="font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                {formatDate(previous.date)}
              </time>
            </Link>
          ) : (
            <div />
          )}
          {next ? (
            <Link
              href={"/posts/" + next.slug}
              className="group flex flex-col gap-2 rounded-md border border-border p-5 transition-colors hover:bg-accent sm:col-start-2 sm:items-end">
              <span className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground">
                Next <ArrowRight size={12} />
              </span>
              <span className="text-sm font-medium leading-snug text-foreground">{next.title}</span>
              <time dateTime={next.date} className="font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                {formatDate(next.date)}
              </time>
            </Link>
          ) : (
            <div />
          )}
        </nav>
      </article>
    </SiteShell>
  );
}
