"use client";

import { motion } from "framer-motion";
import { useEffect, useRef, useState } from "react";

interface SplitTextProps {
  text: string;
  /** "words" splits by word, "chars" splits by character */
  by?: "words" | "chars";
  className?: string;
  delay?: number;
  stagger?: number;
  duration?: number;
  /** Direction of the fall — "up" rises into place, "down" falls into place */
  direction?: "up" | "down";
  once?: boolean;
  as?: "h1" | "h2" | "h3" | "p" | "span";
}

const ITEM_VARIANTS = (direction: "up" | "down", duration: number) => ({
  hidden: {
    opacity: 0,
    y: direction === "up" ? 32 : -32,
    rotateX: direction === "up" ? 12 : -12,
  },
  show: {
    opacity: 1,
    y: 0,
    rotateX: 0,
    transition: {
      duration,
      ease: [0.16, 1, 0.3, 1] as [number, number, number, number],
    },
  },
});

/**
 * SplitText — letter/word reveal for headings.
 *
 * The server HTML (and anything already on screen when the page loads) is the
 * plain text, exactly once: it paints immediately, it is what search engines
 * and AI crawlers read, and screen readers read it normally. Only text that
 * starts below the fold is split into animated pieces; it animates as it
 * scrolls into view and is then swapped back to plain text.
 */
export default function SplitText({
  text,
  by = "words",
  className = "",
  delay = 0,
  stagger = 0.06,
  duration = 0.65,
  direction = "up",
  once = true,
  as: Tag = "span",
}: SplitTextProps) {
  const ref = useRef<HTMLElement>(null);
  const [mode, setMode] = useState<"plain" | "split">("plain");

  // Decide once, after the first paint: split only if off screen.
  useEffect(() => {
    const id = requestAnimationFrame(() => {
      const el = ref.current;
      if (!el) return;
      const r = el.getBoundingClientRect();
      if (r.top >= window.innerHeight || r.bottom <= 0) setMode("split");
    });
    return () => cancelAnimationFrame(id);
  }, []);

  const style = { display: "inline", perspective: "800px" } as const;

  if (mode === "plain") {
    return (
      <Tag ref={ref as never} className={className} style={style}>
        {text}
      </Tag>
    );
  }

  const tokens = by === "words" ? text.split(" ") : text.split("");
  const itemVariants = ITEM_VARIANTS(direction, duration);
  const containerVariants = {
    hidden: {},
    show: { transition: { staggerChildren: stagger, delayChildren: delay } },
  };
  const total = delay + stagger * tokens.length + duration;

  return (
    <Tag ref={ref as never} className={className} style={style}>
      <motion.span
        initial="hidden"
        whileInView="show"
        viewport={{ once, margin: "-40px 0px" }}
        variants={containerVariants}
        style={{ display: "inline" }}
        onAnimationComplete={() => {
          // Back to a single text node once the reveal has finished.
          // (Waits the full reveal time so staggered letters always finish.)
          if (once) setTimeout(() => setMode("plain"), total * 1000 + 100);
        }}
      >
        {tokens.map((token, i) => (
          <span
            key={i}
            style={{ display: "inline-block", overflow: "hidden", lineHeight: 1.1, paddingBottom: "0.05em" }}
          >
            <motion.span variants={itemVariants} style={{ display: "inline-block" }}>
              {token === " " ? "\u00A0" : token}
              {by === "words" && i < tokens.length - 1 ? "\u00A0" : ""}
            </motion.span>
          </span>
        ))}
      </motion.span>
    </Tag>
  );
}
