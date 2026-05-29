"use client";

import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import ScrollProgressBar from "@/components/scroll-progress-bar";

export function ReadingProgress() {
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    const mountFrame = requestAnimationFrame(() => setMounted(true));
    return () => cancelAnimationFrame(mountFrame);
  }, []);

  const progressBar = (
    <div aria-hidden className="fixed inset-x-0 top-0 z-[120] h-0.5 bg-transparent">
      <ScrollProgressBar />
    </div>
  );

  if (!mounted) return null;

  return createPortal(progressBar, document.body);
}
