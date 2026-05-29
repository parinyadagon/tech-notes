"use client";

import { useEffect, useState } from "react";
import { createPortal } from "react-dom";

export function ReadingProgress() {
  const [mounted, setMounted] = useState(false);
  const [progress, setProgress] = useState(0);

  useEffect(() => {
    const mountFrame = requestAnimationFrame(() => setMounted(true));

    const update = () => {
      const scrollTop = window.scrollY;
      const docHeight = document.documentElement.scrollHeight - window.innerHeight;
      const pct = docHeight > 0 ? (scrollTop / docHeight) * 100 : 0;
      setProgress(Math.min(100, Math.max(0, pct)));
    };

    update();
    window.addEventListener("scroll", update, { passive: true });
    window.addEventListener("resize", update);
    return () => {
      cancelAnimationFrame(mountFrame);
      window.removeEventListener("scroll", update);
      window.removeEventListener("resize", update);
    };
  }, []);

  const progressBar = (
    <div aria-hidden className="fixed inset-x-0 top-0 z-[120] h-0.5 bg-transparent">
      <div
        className="h-full bg-foreground transition-[width] duration-75 ease-out"
        style={{ width: `${progress}%` }}
        role="progressbar"
        aria-valuenow={Math.round(progress)}
        aria-valuemin={0}
        aria-valuemax={100}
      />
    </div>
  );

  if (!mounted) return null;

  return createPortal(progressBar, document.body);
}
