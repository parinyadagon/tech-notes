import { ImageResponse } from "next/og";
import { getProject } from "@/lib/api.server";
import { DEFAULT_AUTHOR_NAME, SITE_NAME } from "@/lib/seo";

export const alt = SITE_NAME;
export const size = { width: 1200, height: 630 };
export const contentType = "image/png";

function getImageDescription(name: string, description?: string) {
  const text = description?.trim() || `Project notes for ${name} on ${SITE_NAME}.`;
  return text.length > 170 ? `${text.slice(0, 167).trim()}...` : text;
}

export default async function Image({ params }: { params: Promise<{ name: string }> }) {
  let name = "Project";
  let description = `Selected project notes from ${SITE_NAME}.`;
  let footer = DEFAULT_AUTHOR_NAME;

  try {
    const { name: slug } = await params;
    const project = await getProject(slug);
    name = project.name;
    description = getImageDescription(project.name, project.description);
    footer = project.year ? `${DEFAULT_AUTHOR_NAME} / ${project.year}` : DEFAULT_AUTHOR_NAME;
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
          fontSize: name.length > 60 ? 40 : 50,
          fontWeight: 600,
          lineHeight: 1.2,
          margin: 0,
          marginBottom: 24,
          maxWidth: 960,
        }}>
        {name}
      </h1>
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
      <p
        style={{
          color: "#71717a",
          fontSize: 16,
          margin: 0,
          marginTop: 36,
        }}>
        {footer}
      </p>
    </div>,
    { ...size },
  );
}
