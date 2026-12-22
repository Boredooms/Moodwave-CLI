"use client";

import { useAnimate, useInView } from "framer-motion";
import { useEffect, useRef, type ReactNode } from "react";

interface FadeInProps {
  children: ReactNode;
  delay?: number;
  duration?: number;
  y?: number;
  x?: number;
  className?: string;
  once?: boolean;
}

/**
 * FadeIn — scroll-triggered fade + translate reveal.
 *
 * Content is rendered VISIBLE in the server HTML. After hydration, anything
 * that is already on screen stays as it is (so above-the-fold text paints at
 * first paint and counts for Largest Contentful Paint), and only content
 * below the fold is hidden and animated in as it scrolls into view. The old
 * version rendered everything at opacity 0 until JavaScript had loaded, which
 * pushed LCP to 5–6 s under mobile throttling.
 */
export default function FadeIn({
  children,
  delay = 0,
  duration = 0.65,
  y = 24,
  x = 0,
  className = "",
  once = true,
}: FadeInProps) {
  const [scope, animate] = useAnimate<HTMLDivElement>();
  const inView = useInView(scope, { once, margin: "-50px 0px" });
  const armed = useRef(false);
  const shown = useRef(false);

  // Hide (instantly) only what is off screen when the page loads.
  useEffect(() => {
    const el = scope.current;
    if (!el || typeof window === "undefined") return;
    const r = el.getBoundingClientRect();
    const onScreen = r.top < window.innerHeight && r.bottom > 0;
    if (onScreen) return;
    armed.current = true;
    animate(el, { opacity: 0, y, x }, { duration: 0 });
  }, [animate, scope, x, y]);

  // Reveal when it scrolls into view.
  useEffect(() => {
    const el = scope.current;
    if (!el || !armed.current) return;
    if (inView && !shown.current) {
      shown.current = true;
      animate(el, { opacity: 1, y: 0, x: 0 }, { duration, delay, ease: [0.16, 1, 0.3, 1] });
    } else if (!inView && !once && shown.current) {
      shown.current = false;
      animate(el, { opacity: 0, y, x }, { duration: 0.2 });
    }
  }, [animate, delay, duration, inView, once, scope, x, y]);

  return (
    <div ref={scope} className={className}>
      {children}
    </div>
  );
}
