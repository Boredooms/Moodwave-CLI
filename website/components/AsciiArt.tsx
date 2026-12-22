"use client";

import { useCallback, useEffect, useId, useRef, useState, useSyncExternalStore } from "react";

const ASCII_MAGIC_SRC = "https://www.ascii-magic.com/ascii/ascii.js";

/**
 * Loads the ASCII Magic script exactly once, in the browser only, when the
 * main thread is idle. The script is heavy to start (≈2.8 s of CPU under
 * Lighthouse's mobile throttling), so it must never compete with the page's
 * first paint or its first interaction.
 */
function loadAsciiMagic() {
  if (typeof document === "undefined") return;
  if (document.querySelector("script[data-ascii-magic]")) return;
  const inject = () => {
    if (document.querySelector("script[data-ascii-magic]")) return;
    const script = document.createElement("script");
    script.type = "module";
    script.src = ASCII_MAGIC_SRC;
    script.async = true;
    script.setAttribute("data-ascii-magic", "");
    document.head.appendChild(script);
  };
  const w = window as Window & { requestIdleCallback?: (cb: () => void, opts?: { timeout: number }) => number };
  if (w.requestIdleCallback) w.requestIdleCallback(inject, { timeout: 3000 });
  else setTimeout(inject, 1500);
}

export type AsciiPiece =
  | "aurora-cabin-snowfall"
  | "autumn-pagoda-maples"
  | "campfire-under-stars"
  | "desert-buttes-road"
  | "desert-camp-milky-way"
  | "floating-islands"
  | "fuji-dawn-lake"
  | "ganges-dawn"
  | "golden-gate-fog"
  | "moonlit-mausoleum"
  | "orbit-window-earth"
  | "rainforest-falls-mist"
  | "rainforest-river-canoe"
  | "red-rock-outback-dusk"
  | "redwood-forest-light"
  | "sea-torii-sunset"
  | "slot-canyon-light";

// ─────────────────────────────────────────────────────────────────────────────
// Scroll performance.
//
// Every piece is a ~192×108 grid of coloured characters, i.e. roughly 20,000
// DOM nodes once drawn. Seventeen of those on one page (all animating) is what
// made scrolling stutter. So:
//   1. A piece is only mounted while it is near the viewport, and is removed
//      again once it is well away from it, which keeps the DOM small.
//   2. Only ONE piece animates at a time (the one in the middle of the screen,
//      or the one under the pointer). Every other mounted piece shows a still
//      frame, which costs nothing after it is drawn.
// ─────────────────────────────────────────────────────────────────────────────

let owner: string | null = null;
const listeners = new Set<() => void>();
const emit = () => listeners.forEach((l) => l());
const subscribe = (l: () => void) => {
  listeners.add(l);
  return () => {
    listeners.delete(l);
  };
};
const claim = (id: string) => {
  if (owner !== id) {
    owner = id;
    emit();
  }
};
const release = (id: string) => {
  if (owner === id) {
    owner = null;
    emit();
  }
};

const subscribeNever = () => () => {};

interface AsciiArtProps {
  piece: AsciiPiece;
  /** Dot size for the halftone "dots" look; omit to use the piece default. */
  dotSize?: number;
  /** Always animate (use for a lone piece such as a loading or 404 page). */
  alwaysAnimate?: boolean;
  className?: string;
}

/**
 * Animated ASCII Magic piece rendered with the halftone "dots" look.
 *
 * The art is purely decorative (aria-hidden): always place a real heading or
 * text next to it. It renders on the client only, after the script has been
 * requested, so server rendering and hydration are unaffected.
 */
export default function AsciiArt({ piece, dotSize, alwaysAnimate = false, className }: AsciiArtProps) {
  const id = useId();
  const boxRef = useRef<HTMLDivElement>(null);
  const [near, setNear] = useState(false);

  // false on the server and during hydration, true afterwards in the browser.
  const browser = useSyncExternalStore(
    subscribeNever,
    () => true,
    () => false,
  );

  const currentOwner = useSyncExternalStore(
    subscribe,
    () => owner,
    () => null,
  );
  const animated = alwaysAnimate || currentOwner === id;

  useEffect(() => {
    loadAsciiMagic();
  }, []);

  // Mount only near the viewport; unmount when far away.
  useEffect(() => {
    const el = boxRef.current;
    if (!el) return;
    const io = new IntersectionObserver(([e]) => setNear(e.isIntersecting), {
      // Mount a piece only shortly before it scrolls into view: every
      // mounted piece costs main-thread time to draw, even as a still.
      rootMargin: "120px 0px 120px 0px",
    });
    io.observe(el);
    return () => io.disconnect();
  }, []);

  // The piece crossing the middle band of the screen takes the animation.
  useEffect(() => {
    const el = boxRef.current;
    if (!el || alwaysAnimate) return;
    const io = new IntersectionObserver(
      ([e]) => (e.isIntersecting ? claim(id) : release(id)),
      { rootMargin: "-35% 0px -35% 0px" },
    );
    io.observe(el);
    return () => {
      io.disconnect();
      release(id);
    };
  }, [id, alwaysAnimate]);

  const onEnter = useCallback(() => claim(id), [id]);

  return (
    <div
      ref={boxRef}
      aria-hidden="true"
      className={className}
      onPointerEnter={onEnter}
      onFocus={onEnter}
      style={{
        width: "100%",
        aspectRatio: "16 / 9",
        overflow: "hidden",
        background: "#050505",
        contain: "layout paint style",
      }}
    >
      {browser && near && (
        <ascii-art
          // Remount when switching between still and animated so the
          // attribute change is always picked up.
          key={animated ? "play" : "still"}
          piece={piece}
          look="dots"
          {...(dotSize ? { "dot-size": String(dotSize) } : {})}
          {...(animated ? {} : { still: "" })}
          style={{ display: "block", width: "100%", height: "100%" }}
        />
      )}
    </div>
  );
}
