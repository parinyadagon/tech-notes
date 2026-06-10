import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { headers } from "next/headers";
import type { ReactNode } from "react";
import { ArrowLeft, ArrowUpRight, GitFork } from "lucide-react";

import { SiteShell } from "@/components/site-shell";
import { ShareButtons } from "@/components/share-buttons";
import { getProject, type Project } from "@/lib/api.server";
import { SITE_URL } from "@/lib/config";
import { DEFAULT_AUTHOR_NAME, SITE_LANGUAGE, SITE_LOCALE, SITE_NAME } from "@/lib/seo";

export const revalidate = 300;

export async function generateMetadata({
  params,
}: {
  params: Promise<{ name: string }>;
}): Promise<Metadata> {
  const { name: slug } = await params;

  try {
    const project = await getProject(slug);
    const description =
      project.description || `Project notes for ${project.name}.`;

    return {
      title: project.name,
      description,
      alternates: { canonical: `/projects/${project.slug}` },
      openGraph: {
        locale: SITE_LOCALE,
        siteName: SITE_NAME,
        title: project.name,
        description,
        url: `/projects/${project.slug}`,
        images: [
          {
            url: `/projects/${project.slug}/opengraph-image`,
            width: 1200,
            height: 630,
            alt: project.name,
          },
        ],
      },
      twitter: {
        card: "summary_large_image",
        title: project.name,
        description,
        images: [`/projects/${project.slug}/opengraph-image`],
      },
    };
  } catch {
    return { title: "Project Not Found" };
  }
}

export default async function ProjectPage({
  params,
}: {
  params: Promise<{ name: string }>;
}) {
  const nonce = (await headers()).get("x-nonce") ?? undefined;
  const { name: slug } = await params;
  let project: Project;

  try {
    project = await getProject(slug);
  } catch {
    notFound();
  }
  const projectUrl = `${SITE_URL}/projects/${project.slug}`;
  const projectDescription = project.description || `Project notes for ${project.name}.`;

  return (
    <SiteShell>
      <article className="mx-auto max-w-3xl px-4 pb-14 pt-8 sm:px-6 sm:pb-16 sm:pt-10 lg:pt-12">
        <script
          nonce={nonce}
          suppressHydrationWarning
          type="application/ld+json"
          dangerouslySetInnerHTML={{
            __html: JSON.stringify({
              "@context": "https://schema.org",
              "@graph": [
                {
                  "@type": "CreativeWork",
                  "@id": `${projectUrl}#project`,
                  name: project.name,
                  description: projectDescription,
                  url: projectUrl,
                  inLanguage: SITE_LANGUAGE,
                  image: `${projectUrl}/opengraph-image`,
                  creator: {
                    "@type": "Person",
                    name: DEFAULT_AUTHOR_NAME,
                    url: `${SITE_URL}/about`,
                  },
                  isPartOf: {
                    "@type": "WebSite",
                    "@id": `${SITE_URL}/#website`,
                    name: SITE_NAME,
                  },
                  sameAs: [project.href, project.demo_href].filter(Boolean),
                  dateCreated: project.year || undefined,
                },
                {
                  "@type": "BreadcrumbList",
                  itemListElement: [
                    {
                      "@type": "ListItem",
                      position: 1,
                      name: "Projects",
                      item: `${SITE_URL}/projects`,
                    },
                    {
                      "@type": "ListItem",
                      position: 2,
                      name: project.name,
                      item: projectUrl,
                    },
                  ],
                },
              ],
            }),
          }}
        />
        <Link
          className="inline-flex items-center gap-1.5 font-mono text-xs uppercase tracking-wider text-muted-foreground transition-colors hover:text-foreground"
          href="/projects"
        >
          <ArrowLeft size={12} /> Back to projects
        </Link>

        <header className="mb-10 mt-8 border-b border-border pb-6 sm:mb-12 sm:mt-10 sm:pb-8 lg:mt-12">
          <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">
            Project
          </p>
          <h1 className="mt-4 max-w-3xl text-3xl font-semibold leading-tight text-foreground sm:text-4xl">
            {project.name}
          </h1>
          <div className="mt-5 flex flex-wrap items-center gap-x-3 gap-y-2 font-mono text-xs uppercase tracking-wider text-muted-foreground">
            {project.year ? <span>{project.year}</span> : null}
            {project.href ? (
              <>
                <span aria-hidden="true" className="text-border">
                  /
                </span>
                <ExternalProjectLink href={project.href}>
                  <GitFork size={12} /> Source
                </ExternalProjectLink>
              </>
            ) : null}
            {project.demo_href ? (
              <>
                <span aria-hidden="true" className="text-border">
                  /
                </span>
                <ExternalProjectLink href={project.demo_href}>
                  Demo <ArrowUpRight size={12} />
                </ExternalProjectLink>
              </>
            ) : null}
          </div>
        </header>

        <div className="rounded-lg border border-border/50 bg-card p-5 sm:p-6">
          <p className="text-sm leading-7 text-muted-foreground sm:text-base">
            {projectDescription}
          </p>
        </div>
        <ShareButtons url={projectUrl} />
      </article>
    </SiteShell>
  );
}

function ExternalProjectLink({
  children,
  href,
}: {
  children: ReactNode;
  href: string;
}) {
  return (
    <a
      className="inline-flex items-center gap-1 transition-colors hover:text-foreground"
      href={href}
      rel="noopener noreferrer"
      target="_blank"
    >
      {children}
    </a>
  );
}
