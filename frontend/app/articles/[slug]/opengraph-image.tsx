import { ImageResponse } from "next/og";
import { getArticle } from "@/lib/api.server";
import { getArticleAuthorName, SITE_NAME } from "@/lib/seo";

export const alt = SITE_NAME;
export const size = { width: 1200, height: 630 };
export const contentType = "image/png";

export default async function Image({ params }: { params: { slug: string } }) {
  let title = SITE_NAME;
  let description = "";
  let author = "Parinya";
  let date = "";

  try {
    const article = await getArticle(params.slug);
    title = article.title;
    description = article.description;
    author = getArticleAuthorName(article);
    date = new Date(article.date).toLocaleDateString("th-TH", {
      day: "numeric",
      month: "short",
      year: "numeric",
    });
  } catch {
    // fallback to defaults
  }

  return new ImageResponse(
    <div
      style={{
        background: "#09090b",
        width: "100%",
        height: "100%",
        display: "flex",
        flexDirection: "column",
        justifyContent: "center",
        padding: "80px",
      }}>
      <p
        style={{
          color: "#71717a",
          fontSize: 16,
          letterSpacing: "0.15em",
          textTransform: "uppercase",
        margin: 0,
        marginBottom: 32,
      }}>
        {SITE_NAME}
      </p>
      <h1
        style={{
          color: "#fafafa",
          fontSize: title.length > 60 ? 40 : 50,
          fontWeight: 600,
          lineHeight: 1.2,
          margin: 0,
          marginBottom: description ? 24 : 0,
          maxWidth: 960,
        }}>
        {title}
      </h1>
      {description ? (
        <p
          style={{
            color: "#a1a1aa",
            fontSize: 20,
            margin: 0,
            lineHeight: 1.6,
            maxWidth: 900,
          }}>
          {description}
        </p>
      ) : null}
      <p
        style={{
          color: "#71717a",
          fontSize: 16,
          margin: 0,
          marginTop: 36,
        }}>
        {date ? `By ${author} / ${date}` : `By ${author}`}
      </p>
    </div>,
    { ...size },
  );
}
