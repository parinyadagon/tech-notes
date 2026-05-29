"use client";

import { motion, useScroll, useSpring } from "motion/react";
import { cn } from "@/lib/utils";

type ScrollProgressBarProps = {
  className?: string;
};

export default function ScrollProgressBar({ className }: ScrollProgressBarProps) {
  const { scrollYProgress } = useScroll();
  const scaleX = useSpring(scrollYProgress, {
    stiffness: 160,
    damping: 28,
    restDelta: 0.001,
  });

  return (
    <motion.div
      aria-hidden
      className={cn("h-full origin-left bg-foreground", className)}
      style={{ scaleX }}
    />
  );
}
