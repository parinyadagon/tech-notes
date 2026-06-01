import type { Metadata } from "next";
import { Inter, JetBrains_Mono, IBM_Plex_Sans_Thai } from "next/font/google";
import { cookies } from "next/headers";
import { SITE_URL } from "@/lib/config";
import "./globals.css";
import { ThemeProvider } from "@/components/theme-provider";
import { PageTransitionProvider } from "@/components/page-transition-provider";
import { Toaster } from "@/components/ui/sonner";
import { ActionToastListener } from "@/components/action-toast-listener";

const ibmPlexSansThai = IBM_Plex_Sans_Thai({
  variable: "--font-ibm-plex-sans-thai",
  subsets: ["latin", "thai"],
  display: "swap",
  weight: ["300", "400", "500", "600", "700"],
});

const inter = Inter({
  variable: "--font-inter",
  subsets: ["latin"],
  weight: ["400", "500", "600", "700"],
  display: "swap",
});

const jetbrainsMono = JetBrains_Mono({
  variable: "--font-jetbrains-mono",
  subsets: ["latin"],
  display: "swap",
});

export const metadata: Metadata = {
  metadataBase: new URL(SITE_URL),
  title: {
    default: "Tech Notes — Writing on systems, architecture & AI",
    template: "%s — Tech Notes",
  },
  description: "Writing about high-performance systems, software architecture, and AI.",
  alternates: { canonical: "/" },
  openGraph: {
    type: "website",
    locale: "en_US",
    url: "/",
    siteName: "Tech Notes",
    title: "Tech Notes — Systems, architecture, AI",
    description: "A minimalist tech blog focused on what matters.",
    images: [{ url: "/opengraph-image", width: 1200, height: 630, alt: "Tech Notes" }],
  },
  twitter: {
    card: "summary_large_image",
    title: "Tech Notes — Systems, architecture, AI",
    description: "A minimalist tech blog focused on what matters.",
    images: ["/opengraph-image"],
  },
  robots: {
    index: true,
    follow: true,
    googleBot: { index: true, follow: true },
  },
};

export default async function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  const theme = (await cookies()).get("blog-theme")?.value;
  const initialThemeClass = theme === "dark" ? "dark " : "";
  const initialColorScheme = theme === "dark" ? "dark" : "light";

  return (
    <html
      lang="en"
      className={`${initialThemeClass}${inter.variable} ${jetbrainsMono.variable} ${ibmPlexSansThai.variable} h-full antialiased`}
      style={{ colorScheme: initialColorScheme }}
      suppressHydrationWarning>
      <body className="min-h-full flex flex-col">
        <ThemeProvider>
          <PageTransitionProvider>{children}</PageTransitionProvider>
          <Toaster richColors closeButton position="top-right" />
          <ActionToastListener />
        </ThemeProvider>
      </body>
    </html>
  );
}
