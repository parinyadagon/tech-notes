import Link from "next/link";
import { Pencil, Plus } from "lucide-react";
import { buttonVariants } from "@/components/ui/button";
import { getAdminPosts } from "@/lib/api.server";
import { DeletePostButton } from "./_components/delete-post-button";

export default async function AdminArticlesPage({ searchParams }: { searchParams: Promise<{ status?: string }> }) {
  const { status } = await searchParams;
  const { data: postsRaw } = await getAdminPosts(1, 200, undefined, status);
  const posts = postsRaw ?? [];
  const sorted = [...posts].sort((a, b) => (a.date < b.date ? 1 : -1));

  const tabs = [
    { label: "All", value: undefined },
    { label: "Published", value: "published" },
    { label: "Drafts", value: "draft" },
  ];

  return (
    <section>
      <div className="mb-6 flex items-center justify-between">
        <h2 className="text-lg font-medium text-foreground">Posts</h2>
        <Link href="/admin/posts/new" className={buttonVariants({ size: "sm" })}>
          <Plus size={14} /> New post
        </Link>
      </div>

      {/* Filter tabs */}
      <div className="mb-4 flex gap-1 border-b border-border">
        {tabs.map((tab) => {
          const href = tab.value ? `/admin/posts?status=${tab.value}` : "/admin/posts";
          const active = (status ?? undefined) === tab.value;
          return (
            <Link
              key={tab.label}
              href={href}
              className={`px-3 py-1.5 text-sm font-medium transition-colors ${
                active ? "border-b-2 border-foreground text-foreground" : "text-muted-foreground hover:text-foreground"
              }`}>
              {tab.label}
            </Link>
          );
        })}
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
                <div className="flex items-center gap-2">
                  <p className="truncate text-sm font-medium text-foreground">{post.title}</p>
                  <span
                    className={`shrink-0 rounded px-1.5 py-0.5 font-mono text-[10px] uppercase tracking-wider ${
                      post.status === "published"
                        ? "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400"
                        : "bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400"
                    }`}>
                    {post.status}
                  </span>
                </div>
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
