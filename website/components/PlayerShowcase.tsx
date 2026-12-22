"use client";

import { useState } from "react";
import { motion, AnimatePresence } from "framer-motion";

export interface Shot {
  key: string;
  label: string;
  src: string;
  alt: string;
  caption: string;
  glow: string; // accent behind the frame
}

export const PLAYER_SHOTS: Shot[] = [
  {
    key: "photo",
    label: "Album art",
    src: "/screenshots/player-photo.svg",
    alt: "Moodwave now playing: the album cover fills the whole terminal, under a glass playback panel with title, progress slider and labelled buttons",
    caption: "The song's cover, edge to edge. Photo style.",
    glow: "rgba(124, 92, 255, 0.35)",
  },
  {
    key: "scene",
    label: "Scenes",
    src: "/screenshots/player-scene-dots.svg",
    alt: "The Campfire Under Stars scene drawn as halftone dots behind the player",
    caption: "Campfire Under Stars, one of 17 animated scenes. Dots style.",
    glow: "rgba(255, 140, 60, 0.28)",
  },
  {
    key: "crt",
    label: "CRT",
    src: "/screenshots/player-crt.svg",
    alt: "CRT style: scanlines, RGB fringing and a rolling bar over the album art",
    caption: "Scanlines, RGB fringing and a roll bar. CRT style.",
    glow: "rgba(0, 212, 170, 0.28)",
  },
  {
    key: "braille",
    label: "Braille",
    src: "/screenshots/player-braille.svg",
    alt: "Sea Torii Sunset scene drawn in braille dots with the Tokyo Night theme",
    caption: "Sea Torii Sunset in braille dots. Tokyo Night theme.",
    glow: "rgba(255, 120, 120, 0.28)",
  },
  {
    key: "duotone",
    label: "Duotone",
    src: "/screenshots/player-duotone.svg",
    alt: "Fuji Dawn Lake remapped onto the Dracula theme colours",
    caption: "Fuji Dawn Lake, recoloured by the Dracula theme. Duotone style.",
    glow: "rgba(189, 147, 249, 0.32)",
  },
  {
    key: "ascii",
    label: "ASCII",
    src: "/screenshots/player-ascii.svg",
    alt: "Redwood Forest Light drawn with an ASCII density ramp, Solarized theme",
    caption: "Redwood Forest Light as ASCII. Solarized theme.",
    glow: "rgba(42, 161, 152, 0.3)",
  },
  {
    key: "home",
    label: "Landing",
    src: "/screenshots/home.svg",
    alt: "Moodwave landing screen with the MOODWAVE logo, main menu and visual picker over the Fuji Dawn Lake scene",
    caption: "The landing screen: gradient logo, menu and visual picker.",
    glow: "rgba(0, 212, 170, 0.25)",
  },
];

/**
 * A large terminal screenshot with tabs to switch between the player's
 * looks. The screenshots are rendered by the CLI itself.
 */
export default function PlayerShowcase({ shots = PLAYER_SHOTS, eager = false }: { shots?: Shot[]; eager?: boolean }) {
  const [active, setActive] = useState(0);
  const shot = shots[active];

  return (
    <div className="w-full">
      <div className="relative">
        {/* Soft coloured glow that follows the selected screenshot */}
        <motion.div
          aria-hidden="true"
          className="absolute -inset-6 sm:-inset-10 rounded-[2rem] pointer-events-none"
          animate={{ background: `radial-gradient(60% 60% at 50% 55%, ${shot.glow} 0%, transparent 70%)` }}
          transition={{ duration: 0.6 }}
          style={{ filter: "blur(24px)" }}
        />
        <div
          className="relative rounded-xl overflow-hidden border border-white/[0.08] bg-[#0b0c10]"
          style={{ aspectRatio: "1028 / 654", boxShadow: "0 40px 120px -40px rgba(0,0,0,0.9)" }}
        >
          <AnimatePresence mode="wait" initial={false}>
            <motion.img
              key={shot.key}
              src={shot.src}
              alt={shot.alt}
              decoding="async"
              loading={eager ? "eager" : "lazy"}
              fetchPriority={eager && active === 0 ? "high" : "auto"}
              initial={{ opacity: 0, scale: 1.01 }}
              animate={{ opacity: 1, scale: 1 }}
              exit={{ opacity: 0 }}
              transition={{ duration: 0.35, ease: [0.22, 1, 0.36, 1] }}
              className="absolute inset-0 w-full h-full object-contain"
            />
          </AnimatePresence>
        </div>
      </div>

      <div className="mt-8 flex flex-col items-center gap-4">
        <div role="tablist" aria-label="Player looks" className="flex flex-wrap justify-center gap-2">
          {shots.map((s, i) => (
            <button
              key={s.key}
              role="tab"
              aria-selected={i === active}
              onClick={() => setActive(i)}
              className={`font-mono text-xs px-3.5 py-1.5 rounded-md border transition-colors duration-200 cursor-pointer ${
                i === active
                  ? "bg-white text-black border-white"
                  : "text-[#777] border-white/[0.08] hover:text-white hover:border-white/[0.2]"
              }`}
            >
              {s.label}
            </button>
          ))}
        </div>
        <p className="font-mono text-xs text-[#555] text-center" aria-live="polite">
          {shot.caption}
        </p>
      </div>
    </div>
  );
}
