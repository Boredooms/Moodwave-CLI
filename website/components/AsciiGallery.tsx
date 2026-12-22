"use client";

import AsciiArt, { type AsciiPiece } from "./AsciiArt";
import FadeIn from "./ui/FadeIn";
import SplitText from "./ui/SplitText";

export interface Scene {
  piece: AsciiPiece;
  title: string;
  mood: string;
  desc: string;
  dotSize?: number;
}

export const SCENES: Scene[] = [
  {
    piece: "fuji-dawn-lake",
    title: "Fuji Dawn Lake",
    mood: "focused",
    desc: "A still lake at first light. Steady tempo, nothing to pull you out of the work.",
    dotSize: 80,
  },
  {
    piece: "aurora-cabin-snowfall",
    title: "Aurora Cabin Snowfall",
    mood: "calm",
    desc: "Snow, a warm window and a slow sky. Low energy for readable, quiet code.",
  },
  {
    piece: "campfire-under-stars",
    title: "Campfire Under Stars",
    mood: "debugging",
    desc: "One small fire and a long night. Patient, looping tracks for the hard bug.",
  },
  {
    piece: "floating-islands",
    title: "Floating Islands",
    mood: "experimental",
    desc: "Ideas drifting apart and together. Odd textures for prototypes and spikes.",
  },
  {
    piece: "ganges-dawn",
    title: "Ganges Dawn",
    mood: "minimal",
    desc: "Open water, soft light, few moving parts. Sparse, ambient and unhurried.",
    dotSize: 76,
  },
  {
    piece: "moonlit-mausoleum",
    title: "Moonlit Mausoleum",
    mood: "late-night",
    desc: "Moonlight on old stone. Dark, slow music for the small hours.",
    dotSize: 76,
  },
  {
    piece: "sea-torii-sunset",
    title: "Sea Torii Sunset",
    mood: "polished",
    desc: "A gate in the tide at sunset. Smooth and finished, for release-day cleanup.",
    dotSize: 76,
  },
  {
    piece: "slot-canyon-light",
    title: "Slot Canyon Light",
    mood: "intense",
    desc: "A narrow beam cutting through rock. Tight, driving tracks for a hard push.",
  },
  {
    piece: "redwood-forest-light",
    title: "Redwood Forest Light",
    mood: "focused",
    desc: "Tall trunks and slow shafts of light. Even, unbroken music for deep work.",
  },
  {
    piece: "red-rock-outback-dusk",
    title: "Red Rock Outback Dusk",
    mood: "sprint",
    desc: "Warm rock and a fading sky. Upbeat tracks for the last stretch of the day.",
  },
  {
    piece: "rainforest-river-canoe",
    title: "Rainforest River Canoe",
    mood: "calm",
    desc: "A canoe drifting down a green river. Gentle, flowing music for easy tasks.",
  },
  {
    piece: "rainforest-falls-mist",
    title: "Rainforest Falls Mist",
    mood: "chaotic",
    desc: "Water crashing through the trees. Busy, layered tracks for a messy codebase.",
  },
  {
    piece: "orbit-window-earth",
    title: "Orbit Window Earth",
    mood: "experimental",
    desc: "Earth turning past a window. Spacious, strange sounds for new ideas.",
  },
  {
    piece: "golden-gate-fog",
    title: "Golden Gate Fog",
    mood: "minimal",
    desc: "A bridge fading into fog. Quiet, spare music with plenty of room.",
  },
  {
    piece: "desert-camp-milky-way",
    title: "Desert Camp Milky Way",
    mood: "late-night",
    desc: "A tent under a full sky. Low, warm tracks for working after midnight.",
  },
  {
    piece: "desert-buttes-road",
    title: "Desert Buttes Road",
    mood: "sprint",
    desc: "A long road between buttes. Steady forward motion for a fast build.",
  },
  {
    piece: "autumn-pagoda-maples",
    title: "Autumn Pagoda Maples",
    mood: "polished",
    desc: "A pagoda behind red maples. Refined, tidy music for finishing touches.",
  },
];

/**
 * Grid of animated scenes. With limit, shows the first N and links to the
 * full /scenes gallery (keeps the home page light).
 */
export default function AsciiGallery({ limit }: { limit?: number }) {
  const scenes = limit ? SCENES.slice(0, limit) : SCENES;
  return (
    <section className="divider section-pad" id="moods">
      <div className="container-page">
        <div className="mb-14">
          <p className="font-mono text-xs text-[#444] uppercase tracking-[0.2em] mb-4">
            <SplitText text="Moods" by="chars" delay={0.1} />
          </p>
          <h2
            className="font-mono font-semibold text-white mb-4"
            style={{ fontSize: "clamp(1.4rem, 2.5vw, 2rem)", letterSpacing: "-0.025em" }}
          >
            <SplitText text="Every mood has a scene." by="words" delay={0.25} />
          </h2>
          <p className="text-[#666] max-w-xl leading-relaxed">
            Moodwave picks music from the mood it reads in your repository. These are
            {" "}{SCENES.length} of the scenes that go with those moods, drawn as halftone dots.
            Move the pointer over one, or scroll it to the middle of the screen, to play it.
          </p>
        </div>

        <div className="grid sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {scenes.map((s, i) => (
            <FadeIn key={s.piece} delay={0.05 + (i % 3) * 0.06} y={16} className="w-full h-full">
              <figure
                className="h-full flex flex-col m-0 rounded-lg overflow-hidden"
                style={{
                  background: "#080808",
                  border: "1px solid rgba(255,255,255,0.06)",
                  contentVisibility: "auto",
                  containIntrinsicSize: "auto 420px",
                }}
              >
                <AsciiArt piece={s.piece} dotSize={s.dotSize} />
                <figcaption className="p-6">
                  <p className="font-mono text-[0.65rem] text-[#444] uppercase tracking-[0.2em] mb-2">
                    {s.mood}
                  </p>
                  <h3 className="font-mono text-sm font-semibold text-white mb-2">{s.title}</h3>
                  <p className="text-sm text-[#666] leading-relaxed">{s.desc}</p>
                </figcaption>
              </figure>
            </FadeIn>
          ))}

          {/* Closing card so the last row is full */}
          <FadeIn delay={0.1} y={16} className="w-full h-full">
            {limit ? (
              <a
                href="/scenes"
                className="group h-full flex flex-col justify-center rounded-lg p-8 transition-colors duration-200 hover:bg-[#111]"
                style={{ background: "#0d0d0d", border: "1px solid rgba(255,255,255,0.06)", minHeight: 220 }}
              >
                <p className="font-mono text-[0.65rem] text-[#444] uppercase tracking-[0.2em] mb-3">
                  {SCENES.length - scenes.length} more
                </p>
                <h3 className="font-mono text-sm font-semibold text-white mb-3">See all {SCENES.length} scenes →</h3>
                <p className="text-sm text-[#666] leading-relaxed">
                  Every scene, the mood it plays for, and how to switch between them in the player.
                </p>
              </a>
            ) : (
              <div
                className="h-full flex flex-col justify-center rounded-lg p-8"
                style={{ background: "#0d0d0d", border: "1px solid rgba(255,255,255,0.06)", minHeight: 220 }}
              >
                <p className="font-mono text-[0.65rem] text-[#444] uppercase tracking-[0.2em] mb-3">
                  Your mood
                </p>
                <h3 className="font-mono text-sm font-semibold text-white mb-3">What does your repo feel like?</h3>
                <p className="text-sm text-[#666] leading-relaxed mb-5">
                  Run a scan and Moodwave picks the mood, the music and the scene for you.
                </p>
                <code className="font-mono text-xs text-[#888] rounded px-3 py-2 border border-white/[0.06] self-start" style={{ background: "#080808" }}>
                  moodwave scan
                </code>
              </div>
            )}
          </FadeIn>
        </div>
      </div>
    </section>
  );
}
