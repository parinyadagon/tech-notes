export type Project = {
  name: string;
  description: string;
  href: string;
  year: string;
};

export const seedProjects: Project[] = [
  {
    name: "edge-cache",
    description: "Tiny, allocation-free LRU cache for edge runtimes. <2KB gzipped.",
    href: "https://github.com",
    year: "2025",
  },
  {
    name: "promptlint",
    description: "Static analysis for LLM prompts — catches silent failures early.",
    href: "https://github.com",
    year: "2024",
  },
  {
    name: "zerocopy-stream",
    description: "Streaming JSON parser that avoids intermediate allocations in hot paths.",
    href: "https://github.com",
    year: "2024",
  },
];
