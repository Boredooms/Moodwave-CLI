"use client";

import Link from "next/link";
import Nav from "../../components/Nav";
import SplitText from "../../components/ui/SplitText";
import FadeIn from "../../components/ui/FadeIn";
import PlayerShowcase from "../../components/PlayerShowcase";
import AsciiArt, { type AsciiPiece } from "../../components/AsciiArt";
import { BreadcrumbsJsonLd } from "../../components/StructuredData";

const styles = [
  { name: "Photo", key: "Auto for covers", desc: "Clean full-colour half blocks — the closest the terminal gets to the real picture.", src: "/screenshots/player-photo.svg" },
  { name: "Dots", key: "Auto for scenes", desc: "A rotating halftone screen; dot size follows brightness.", src: "/screenshots/player-scene-dots.svg" },
  { name: "Braille", key: "", desc: "Error-diffused 2×4 braille dot matrix, tinted by the image.", src: "/screenshots/player-braille.svg" },
  { name: "CRT", key: "", desc: "Scanlines, RGB fringing, a vignette and a rolling bar.", src: "/screenshots/player-crt.svg" },
  { name: "ASCII", key: "", desc: "A ten-glyph density ramp over a dimmed colour fill.", src: "/screenshots/player-ascii.svg" },
  { name: "Duotone", key: "", desc: "The picture remapped onto your theme's colours with a liquid warp.", src: "/screenshots/player-duotone.svg" },
];

const moodScenes: { mood: string; piece: AsciiPiece; title: string }[] = [
  { mood: "focused", piece: "fuji-dawn-lake", title: "Fuji Dawn Lake" },
  { mood: "calm", piece: "aurora-cabin-snowfall", title: "Aurora Cabin Snowfall" },
  { mood: "debugging", piece: "campfire-under-stars", title: "Campfire Under Stars" },
  { mood: "experimental", piece: "floating-islands", title: "Floating Islands" },
  { mood: "minimal", piece: "ganges-dawn", title: "Ganges Dawn" },
  { mood: "late-night", piece: "moonlit-mausoleum", title: "Moonlit Mausoleum" },
  { mood: "polished", piece: "sea-torii-sunset", title: "Sea Torii Sunset" },
  { mood: "intense", piece: "slot-canyon-light", title: "Slot Canyon Light" },
  { mood: "sprint", piece: "red-rock-outback-dusk", title: "Red Rock Outback Dusk" },
  { mood: "chaotic", piece: "rainforest-falls-mist", title: "Rainforest Falls Mist" },
];

const extraScenes = [
  "Autumn Pagoda Maples", "Desert Buttes Road", "Desert Camp Milky Way", "Golden Gate Fog",
  "Orbit Window Earth", "Rainforest River Canoe", "Redwood Forest Light",
];

const keys: [string, string][] = [
  ["Space", "Pause / resume"],
  ["← / →", "Seek 10 seconds"],
  ["N", "Next track"],
  ["L", "Repeat: off → one → all"],
  ["V · Shift+S", "Next / previous visual"],
  ["A", "Back to the song's album art"],
  ["M · Shift+M", "Next / previous drawing style"],
  ["F", "Hide / show the panel"],
  ["P · O", "Live queue · personal playlist"],
  ["Tab", "Back to the player from any screen"],
  ["Esc", "Menu (music keeps playing)"],
  ["X", "Stop playback"],
  ["T", "Themes"],
  ["Q", "Quit"],
];

const mouse: [string, string][] = [
  ["Hover", "Rows and buttons light up; theme rows preview live"],
  ["Click a button or row", "Press it / select or play it"],
  ["Click the progress bar", "Seek there (hover shows the time)"],
  ["Click the art", "Pause / resume"],
  ["Wheel over the player", "Switch visuals"],
  ["Right-click", "Previous visual"],
];

const themes = [
  { name: "Midnight", bg: "#0d0d0d", hi: "#00d4aa", ac: "#7c5cff" },
  { name: "Dracula", bg: "#282a36", hi: "#bd93f9", ac: "#ff79c6" },
  { name: "Nord", bg: "#2e3440", hi: "#88c0d0", ac: "#81a1c1" },
  { name: "Tokyo Night", bg: "#1a1b26", hi: "#7aa2f7", ac: "#bb9af7" },
  { name: "Gruvbox", bg: "#1d2021", hi: "#fabd2f", ac: "#b8bb26" },
  { name: "Catppuccin", bg: "#1e1e2e", hi: "#89b4fa", ac: "#cba6f7" },
  { name: "Solarized", bg: "#002b36", hi: "#2aa198", ac: "#6c71c4" },
];

function SectionHead({ eyebrow, title, children }: { eyebrow: string; title: string; children?: React.ReactNode }) {
  return (
    <FadeIn>
      <p className="font-mono text-xs text-[#444] uppercase tracking-[0.2em] mb-2">{eyebrow}</p>
      <h2 className="font-mono font-semibold text-white text-xl md:text-2xl mb-4">{title}</h2>
      {children && <p className="text-[#666] max-w-2xl leading-relaxed mb-10">{children}</p>}
    </FadeIn>
  );
}

function KeyTable({ rows, head }: { rows: [string, string][]; head: [string, string] }) {
  return (
    <div className="rounded-lg border border-white/[0.06] overflow-hidden">
      <table className="w-full text-sm">
        <thead>
          <tr className="bg-white/[0.02] text-left">
            <th className="font-mono text-[0.7rem] uppercase tracking-[0.15em] text-[#555] font-normal px-4 py-3">{head[0]}</th>
            <th className="font-mono text-[0.7rem] uppercase tracking-[0.15em] text-[#555] font-normal px-4 py-3">{head[1]}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map(([k, v]) => (
            <tr key={k} className="border-t border-white/[0.05]">
              <td className="px-4 py-2.5 whitespace-nowrap">
                <kbd className="font-mono text-xs text-white bg-white/[0.06] border border-white/[0.1] rounded px-2 py-0.5">{k}</kbd>
              </td>
              <td className="px-4 py-2.5 text-[#888]">{v}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export default function PlayerPage() {
  return (
    <div style={{ background: "#080808", minHeight: "100vh", color: "#ffffff", paddingBottom: "100px", position: "relative" }}>
      <BreadcrumbsJsonLd
        items={[
          { name: "Home", url: "https://www.moodwave-cli.xyz" },
          { name: "Player", url: "https://www.moodwave-cli.xyz/player" },
        ]}
      />
      <Nav version="v2.1.0" />

      {/* Hero */}
      <section className="relative pt-28 md:pt-32 pb-16 overflow-hidden border-b border-white/[0.05]">
        <div className="container-page relative z-10">
          <div className="text-center mb-14">
            <p className="font-mono text-xs text-[#555] uppercase tracking-[0.2em] mb-4">
              <SplitText text="New in v2.1.0" by="chars" delay={0.15} stagger={0.03} direction="down" />
            </p>
            <h1 className="font-mono font-semibold text-white tracking-tight leading-tight mb-5" style={{ fontSize: "clamp(2rem, 5vw, 3.5rem)" }}>
              <SplitText text="The player" by="chars" delay={0.35} stagger={0.05} direction="down" />
            </h1>
            <p className="text-[#666] max-w-2xl mx-auto text-sm md:text-base leading-relaxed">
              The whole terminal becomes the album art — or one of 17 animated scenes picked for your
              mood. A glass panel floats on top with everything you need, and every control works
              with the keyboard and the mouse.
            </p>
          </div>
          {/* Not wrapped in an entrance animation: the first screenshot is
              this page's LCP element and must paint without waiting for JS. */}
          <PlayerShowcase eager />
          <p className="font-mono text-[0.7rem] text-[#444] text-center mt-6">
            Screenshots are rendered by Moodwave itself. Covers shown are Moodwave&apos;s generated artwork.
          </p>
        </div>
      </section>

      {/* Visuals */}
      <section className="py-16 md:py-20 border-b border-white/[0.05]">
        <div className="container-page">
          <SectionHead eyebrow="Visuals" title="Album art, or a scene for your mood">
            Each YouTube track&apos;s cover is fetched in the background and drawn across the terminal;
            tracks without one get a generated cover. Press <kbd className="font-mono text-xs text-white">V</kbd> to
            switch to the scene that matches your detected mood, keep pressing to walk through all 17,
            and <kbd className="font-mono text-xs text-white">A</kbd> brings the cover back. Scenes loop seamlessly
            with interpolated frames.
          </SectionHead>
          <div className="grid sm:grid-cols-2 lg:grid-cols-5 gap-3">
            {moodScenes.map((s, i) => (
              <FadeIn key={s.piece} delay={0.04 * (i % 5)} y={12}>
                <figure className="m-0 rounded-lg overflow-hidden border border-white/[0.06] bg-[#080808]" style={{ contentVisibility: "auto", containIntrinsicSize: "auto 240px" }}>
                  <AsciiArt piece={s.piece} />
                  <figcaption className="px-3.5 py-3">
                    <p className="font-mono text-[0.6rem] text-[#444] uppercase tracking-[0.2em] mb-1">{s.mood}</p>
                    <p className="font-mono text-xs text-white">{s.title}</p>
                  </figcaption>
                </figure>
              </FadeIn>
            ))}
          </div>
          <p className="text-sm text-[#555] mt-6">
            Also included: {extraScenes.join(" · ")}. Scenes come from the MIT-licensed{" "}
            <a href="https://github.com/kailashsr38/ascii-magic-art" target="_blank" rel="noopener noreferrer" className="text-[#888] hover:text-white underline underline-offset-4">ascii-magic-art</a>{" "}
            library.
          </p>
        </div>
      </section>

      {/* Styles */}
      <section className="py-16 md:py-20 border-b border-white/[0.05]">
        <div className="container-page">
          <SectionHead eyebrow="Drawing styles" title="Six ways to draw the picture">
            Press <kbd className="font-mono text-xs text-white">M</kbd> (or click <em>Style</em>) to change how the
            visual is drawn. <span className="text-[#888]">Auto</span>, the default, uses Photo for album covers and
            Dots for scenes.
          </SectionHead>
          <div className="grid md:grid-cols-2 lg:grid-cols-3 gap-5">
            {styles.map((s, i) => (
              <FadeIn key={s.name} delay={0.05 * (i % 3)} y={16}>
                <figure className="m-0 h-full rounded-lg overflow-hidden border border-white/[0.06] bg-[#0b0c10] flex flex-col">
                  {/* eslint-disable-next-line @next/next/no-img-element */}
                  <img src={s.src} alt={`${s.name} drawing style`} loading="lazy" decoding="async" className="block w-full h-auto" />
                  <figcaption className="p-5 border-t border-white/[0.05]">
                    <div className="flex items-center gap-2 mb-1.5">
                      <h3 className="font-mono text-sm font-semibold text-white">{s.name}</h3>
                      {s.key && <span className="font-mono text-[0.6rem] uppercase tracking-[0.15em] text-[#555] border border-white/[0.08] rounded px-1.5 py-0.5">{s.key}</span>}
                    </div>
                    <p className="text-sm text-[#666] leading-relaxed">{s.desc}</p>
                  </figcaption>
                </figure>
              </FadeIn>
            ))}
          </div>
        </div>
      </section>

      {/* Controls */}
      <section className="py-16 md:py-20 border-b border-white/[0.05]">
        <div className="container-page">
          <SectionHead eyebrow="Controls" title="Keyboard and mouse">
            Every button on screen shows its label and answers to a click; every action also has a key.
          </SectionHead>
          <div className="grid lg:grid-cols-2 gap-6">
            <FadeIn><KeyTable head={["Key", "Action"]} rows={keys} /></FadeIn>
            <FadeIn delay={0.1}>
              <KeyTable head={["Mouse", "Action"]} rows={mouse} />
              <div className="mt-6 rounded-lg border border-white/[0.06] overflow-hidden bg-[#0b0c10]">
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img src="/screenshots/search-results.svg" alt="Search results panel over a scene" loading="lazy" decoding="async" className="block w-full h-auto" />
              </div>
            </FadeIn>
          </div>
        </div>
      </section>

      {/* Themes */}
      <section className="py-16 md:py-20 border-b border-white/[0.05]">
        <div className="container-page">
          <SectionHead eyebrow="Themes" title="Seven themes, applied to everything">
            Press <kbd className="font-mono text-xs text-white">T</kbd>. Panels, buttons, sliders, text and the
            Duotone style all follow the theme, and hovering a theme previews it live.
          </SectionHead>
          <div className="grid lg:grid-cols-[1fr_1.2fr] gap-8 items-start">
            <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-2 gap-3">
              {themes.map((t, i) => (
                <FadeIn key={t.name} delay={0.03 * i} y={10}>
                  <div className="rounded-lg border border-white/[0.06] p-4" style={{ background: t.bg }}>
                    <div className="flex gap-1.5 mb-3">
                      <span className="w-6 h-2 rounded-full" style={{ background: t.hi }} />
                      <span className="w-6 h-2 rounded-full" style={{ background: t.ac }} />
                    </div>
                    <p className="font-mono text-xs" style={{ color: t.hi }}>{t.name}</p>
                  </div>
                </FadeIn>
              ))}
            </div>
            <FadeIn delay={0.1}>
              <div className="rounded-lg border border-white/[0.06] overflow-hidden bg-[#0b0c10]">
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img src="/screenshots/themes.svg" alt="Theme picker with colour swatches" loading="lazy" decoding="async" className="block w-full h-auto" />
              </div>
            </FadeIn>
          </div>
        </div>
      </section>

      {/* CTA */}
      <section className="py-16 md:py-20">
        <div className="container-page text-center">
          <FadeIn>
            <h2 className="font-mono font-semibold text-white text-xl md:text-2xl mb-4">Try it in your terminal</h2>
            <p className="text-[#666] mb-8">Install, then run <code className="font-mono text-white">moodwave</code> inside any repository.</p>
            <div className="flex flex-wrap items-center justify-center gap-6 font-mono text-sm">
              <Link href="/#install" className="text-white border border-white/[0.15] hover:border-white/[0.4] rounded-md px-4 py-2 transition-colors">Install</Link>
              <a href="/docs" className="text-[#888] hover:text-white transition-colors">Docs</a>
              <a href="/changelog" className="text-[#888] hover:text-white transition-colors">What&apos;s new</a>
            </div>
          </FadeIn>
        </div>
      </section>
    </div>
  );
}
