import { notFound } from "next/navigation";
import { getPost } from "@/lib/api.server";
import { EditPostForm } from "../_components/edit-post-form";

export default async function EditPostPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  let post;
  try {
    post = await getPost(slug);
  } catch {
    notFound();
  }
  return <EditPostForm post={post} />;
}
