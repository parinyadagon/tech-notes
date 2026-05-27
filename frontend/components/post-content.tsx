"use client";

import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import rehypeRaw from "rehype-raw";
import { CodeBlock } from "./code-block";

export function ArticleContent({ source }: { source: string }) {
  return (
    <div className="prose-article">
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        rehypePlugins={[rehypeRaw]}
        components={{
          pre({ children }) {
            // Let CodeBlock handle all its own styling — strip the default <pre> wrapper
            return <>{children}</>;
          },
          code({ className, children, ...props }) {
            const match = /language-(\w+)/.exec(className || "");
            const isBlock = !props.node?.position || String(children).includes("\n");
            if (isBlock) {
              return <CodeBlock code={String(children).replace(/\n$/, "")} lang={match?.[1] ?? "text"} />;
            }
            return (
              <code className={className} {...props}>
                {children}
              </code>
            );
          },
        }}>
        {source}
      </ReactMarkdown>
    </div>
  );
}
