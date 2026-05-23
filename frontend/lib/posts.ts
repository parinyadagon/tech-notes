export type Article = {
  slug: string;
  title: string;
  description: string;
  date: string; // ISO
  readingTime: string;
  tags: string[];
  content: string; // markdown-ish (we render plain blocks)
};

export const seedArticles: Article[] = [
  {
    slug: "designing-high-performance-systems",
    title: "Designing High-Performance Systems",
    description: "Notes on building software that scales — from zero-copy I/O to careful cache design.",
    date: "2025-03-14",
    readingTime: "8 min read",
    tags: ["systems", "performance"],
    content: `## The cost of a function call

Modern CPUs are absurdly fast. The bottleneck in most applications isn't compute — it's memory access patterns, branch prediction, and the chatter between subsystems.

When designing for performance, the first question is rarely *"what algorithm?"* but rather *"where does the data live, and how does it flow?"*

\`\`\`ts
// Naive: allocates, copies, traverses twice
const upper = items
  .filter((x) => x.active)
  .map((x) => x.name.toUpperCase());

// Single pass, single allocation
const upper: string[] = [];
for (const x of items) {
  if (x.active) upper.push(x.name.toUpperCase());
}
\`\`\`

The second version isn't "uglier" — it's honest about what's happening.

## Three principles

1. **Measure before optimizing.** Intuition is wrong more often than you'd like.
2. **Keep the hot path small.** Cold code can be elegant; hot code should be boring.
3. **Embrace mechanical sympathy.** The hardware has opinions. Listen to them.

## Closing thought

Performance isn't a feature you bolt on at the end. It's a consequence of the decisions you make at every layer — from the data model to the deploy topology.`,
  },
  {
    slug: "thinking-in-architecture",
    title: "Thinking in Architecture",
    description: "Why software architecture is less about diagrams and more about decisions you can defend.",
    date: "2025-02-02",
    readingTime: "6 min read",
    tags: ["architecture"],
    content: `## What architecture really is

Architecture is the set of decisions that are expensive to change later. Everything else is just code.

A good architect doesn't draw boxes — they articulate trade-offs. Latency vs. consistency. Coupling vs. cohesion. Velocity vs. durability.

\`\`\`bash
# A useful exercise: list every "we can't easily change this" in your system.
# That list IS your architecture.
\`\`\`

## The four questions

Before a major design decision, ask:

- What does this **enable**?
- What does this **forbid**?
- What does this **assume**?
- What happens when those assumptions break?

If you can answer all four crisply, you have an architecture. If not, you have a vibe.`,
  },
  {
    slug: "ai-as-an-interface",
    title: "AI as an Interface, Not a Feature",
    description: "Treating language models as a new UI primitive — and what that means for product design.",
    date: "2025-01-08",
    readingTime: "5 min read",
    tags: ["ai", "product"],
    content: `## A new primitive

Buttons. Forms. Tables. And now: prompts.

Treating an LLM as a "feature" leads to bolted-on chat windows. Treating it as an *interface* leads to products where natural language is woven into how users think and act.

## The shift

The interesting question isn't *"can we add AI here?"* — it's *"what becomes possible when intent is the input?"*

\`\`\`tsx
// Old: rigid form
<form>
  <input name="from" />
  <input name="to" />
  <button>Search</button>
</form>

// New: intent
<PromptBox placeholder="A weekend in Kyoto next month, under $1500" />
\`\`\`

Both can power the same booking flow. Only one matches how people actually think.`,
  },
];
