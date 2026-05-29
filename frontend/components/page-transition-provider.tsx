"use client";

import { useEffect, useRef, useState } from "react";
import { usePathname, useRouter } from "next/navigation";
import { AnimatePresence, motion, useReducedMotion } from "framer-motion";

const ENTER_DELAY_MS = 160;
const FALLBACK_HIDE_MS = 900;

function isModifiedClick(event: MouseEvent) {
  return event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0;
}

function isSamePageHash(current: URL, next: URL) {
  return current.pathname === next.pathname && current.search === next.search && current.hash !== next.hash;
}

function shouldHandleLink(anchor: HTMLAnchorElement, event: MouseEvent) {
  if (event.defaultPrevented || isModifiedClick(event)) return false;
  if (anchor.target && anchor.target !== "_self") return false;
  if (anchor.hasAttribute("download") || anchor.dataset.noTransition === "true") return false;

  const href = anchor.getAttribute("href");
  if (!href || href.startsWith("#") || href.startsWith("mailto:") || href.startsWith("tel:")) return false;

  const current = new URL(window.location.href);
  const next = new URL(anchor.href);
  if (next.origin !== current.origin) return false;
  if (isSamePageHash(current, next)) return false;
  if (next.href === current.href) return false;

  return true;
}

export function PageTransitionProvider({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const prefersReducedMotion = useReducedMotion();
  const [isVisible, setIsVisible] = useState(() => !prefersReducedMotion);
  const hideTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const navigateTimer = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    const frame = requestAnimationFrame(() => {
      setIsVisible(false);
    });
    return () => cancelAnimationFrame(frame);
  }, []);

  useEffect(() => {
    if (prefersReducedMotion) return;
    const frame = requestAnimationFrame(() => {
      setIsVisible(false);
    });
    return () => cancelAnimationFrame(frame);
  }, [pathname, prefersReducedMotion]);

  useEffect(() => {
    if (prefersReducedMotion) return;

    function clearTimers() {
      if (hideTimer.current) clearTimeout(hideTimer.current);
      if (navigateTimer.current) clearTimeout(navigateTimer.current);
    }

    function onClick(event: MouseEvent) {
      const target = event.target;
      if (!(target instanceof Element)) return;

      const anchor = target.closest("a");
      if (!anchor || !shouldHandleLink(anchor, event)) return;

      event.preventDefault();
      clearTimers();
      setIsVisible(true);

      const next = new URL(anchor.href);
      const href = `${next.pathname}${next.search}${next.hash}`;

      navigateTimer.current = setTimeout(() => {
        router.push(href);
        hideTimer.current = setTimeout(() => setIsVisible(false), FALLBACK_HIDE_MS);
      }, ENTER_DELAY_MS);
    }

    document.addEventListener("click", onClick, true);
    return () => {
      clearTimers();
      document.removeEventListener("click", onClick, true);
    };
  }, [router, prefersReducedMotion]);

  return (
    <>
      {children}
      <AnimatePresence>
        {isVisible && (
          <motion.div
            aria-hidden="true"
            className="fixed top-14 right-0 bottom-0 left-0 z-[100] pointer-events-none bg-background"
            initial={{ opacity: 1 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.32, ease: [0.22, 1, 0.36, 1] }}
          />
        )}
      </AnimatePresence>
    </>
  );
}
