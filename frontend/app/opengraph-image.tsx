import { ImageResponse } from "next/og";
import { SITE_URL } from "@/lib/config";
import { SITE_NAME } from "@/lib/seo";

export const alt = SITE_NAME;
export const size = { width: 1200, height: 630 };
export const contentType = "image/png";

export default function Image() {
  const hostname = new URL(SITE_URL).hostname;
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
          marginBottom: 24,
        }}>
        {SITE_NAME}
      </p>
      <h1
        style={{
          color: "#fafafa",
          fontSize: 52,
          fontWeight: 600,
          lineHeight: 1.15,
          margin: 0,
          marginBottom: 32,
          maxWidth: 960,
        }}>
        Software notes, tradeoffs, and lessons learned while building.
      </h1>
      <p style={{ color: "#52525b", fontSize: 18, margin: 0 }}>{hostname}</p>
    </div>,
    { ...size },
  );
}
