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
    default: "Tech Notes by Parinya - Software notes and lessons",
    template: "%s - Tech Notes by Parinya",
  },
  description: "Short essays, technical notes, and lessons from building software.",
  icons: {
    icon: [{ url: "/favicon.svg", type: "image/svg+xml" }],
    shortcut: "/favicon.svg",
  },
  alternates: { canonical: "/" },
  openGraph: {
    type: "website",
    locale: "en_US",
    url: "/",
    siteName: "Tech Notes",
    title: "Tech Notes by Parinya",
    description: "Short essays, technical notes, and lessons from building software.",
    images: [{ url: "/opengraph-image", width: 1200, height: 630, alt: "Tech Notes by Parinya" }],
  },
  twitter: {
    card: "summary_large_image",
    title: "Tech Notes by Parinya",
    description: "Short essays, technical notes, and lessons from building software.",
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
