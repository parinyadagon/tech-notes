import Link from "next/link";
import { Pencil, Plus } from "lucide-react";
import { buttonVariants } from "@/components/ui/button";
import { getPosts } from "@/lib/api.server";
import { DeletePostButton } from "./_components/delete-post-button";

export default async function AdminArticlesPage() {
  const { data: postsRaw } = await getPosts(1, 200);
  const posts = postsRaw ?? [];
  const sorted = [...posts].sort((a, b) => (a.date < b.date ? 1 : -1));

  return (
    <section>
      <div className="mb-6 flex items-center justify-between">
        <h2 className="text-lg font-medium text-foreground">Posts</h2>
        <Link href="/admin/posts/new" className={buttonVariants({ size: "sm" })}>
          <Plus size={14} /> New post
        </Link>
      </div>

      {sorted.length === 0 ? (
        <p className="rounded-md border border-dashed border-border p-8 text-center text-sm text-muted-foreground">
          No posts yet. Create one to get started.
        </p>
      ) : (
        <ul className="divide-y divide-border border-y border-border">
          {sorted.map((post) => (
            <li key={post.id} className="flex items-center justify-between gap-4 py-4">
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-medium text-foreground">{post.title}</p>
                <p className="mt-1 font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                  {post.date} · {post.slug}
                </p>
              </div>
              <div className="flex shrink-0 gap-2">
                <Link href={"/admin/posts/" + post.slug} className={buttonVariants({ size: "sm", variant: "outline" })}>
                  <Pencil size={14} /> Edit
                </Link>
                <DeletePostButton slug={post.slug} title={post.title} />
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
