import type { Metadata } from "next";
import Nav from "../../components/Nav";
import AsciiGallery from "../../components/AsciiGallery";
import { BreadcrumbsJsonLd } from "../../components/StructuredData";

export const metadata: Metadata = {
  title: "17 Animated ASCII Art Scenes for Your Terminal",
  description:
    "All 17 animated ASCII art scenes in Moodwave, from Fuji Dawn Lake to Campfire Under Stars, the coding mood each plays for, and how to switch them.",
  alternates: { canonical: "https://www.moodwave-cli.xyz/scenes" },
  openGraph: {
    title: "Moodwave Scenes — animated ASCII art for your terminal",
    description: "17 animated halftone scenes, one for every coding mood.",
    url: "https://www.moodwave-cli.xyz/scenes",
  },
};

const howTo: [string, string][] = [
  ["V / Shift+S", "Next / previous visual: album art, then your mood's scene, then every scene"],
  ["A", "Back to the song's album art"],
  ["M / Shift+M", "Change the drawing style (Dots, Photo, Braille, CRT, ASCII, Duotone)"],
  ["Mouse wheel", "Flip through visuals over the player"],
];

export default function ScenesPage() {
  return (
    <main style={{ background: "#080808", minHeight: "100vh", color: "#fff", paddingBottom: 100 }}>
      <BreadcrumbsJsonLd
        items={[
          { name: "Home", url: "https://www.moodwave-cli.xyz" },
          { name: "Scenes", url: "https://www.moodwave-cli.xyz/scenes" },
        ]}
      />
      <Nav version="v2.1.0" />

      <header className="pt-28 md:pt-32 pb-4 border-b border-white/[0.05]">
        <div className="container-page text-center pb-12">
          <p className="font-mono text-xs text-[#555] uppercase tracking-[0.2em] mb-4">Scenes</p>
          <h1 className="font-mono font-semibold text-white tracking-tight leading-tight mb-5" style={{ fontSize: "clamp(2rem, 5vw, 3.25rem)" }}>
            Animated ASCII art scenes
          </h1>
          <p className="text-[#666] max-w-2xl mx-auto text-sm md:text-base leading-relaxed">
            Moodwave can fill your terminal with one of 17 animated scenes while the music plays. Each of the
            ten coding moods has its own scene, picked automatically after a repository scan. The other seven
            are a key press away.
          </p>
        </div>
      </header>

      <AsciiGallery />

      <section className="py-16 md:py-20 border-t border-white/[0.05]">
        <div className="container-page grid lg:grid-cols-2 gap-12">
          <div>
            <h2 className="font-mono font-semibold text-white text-xl md:text-2xl mb-4">Switching scenes in the player</h2>
            <p className="text-[#666] leading-relaxed mb-6">
              Scenes play behind every screen, under the glass playback panel. They are pre-rendered loops with
              interpolated frames and a cross-faded seam, so motion stays smooth at any terminal size. See the{" "}
              <a href="/player" className="text-[#aaa] hover:text-white underline underline-offset-4">player tour</a>{" "}
              for screenshots of every style.
            </p>
            <div className="rounded-lg border border-white/[0.06] overflow-hidden">
              <table className="w-full text-sm">
                <tbody>
                  {howTo.map(([k, v]) => (
                    <tr key={k} className="border-t border-white/[0.05] first:border-t-0">
                      <td className="px-4 py-2.5 whitespace-nowrap">
                        <kbd className="font-mono text-xs text-white bg-white/[0.06] border border-white/[0.1] rounded px-2 py-0.5">{k}</kbd>
                      </td>
                      <td className="px-4 py-2.5 text-[#888]">{v}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
          <div>
            <h2 className="font-mono font-semibold text-white text-xl md:text-2xl mb-4">Where the scenes come from</h2>
            <p className="text-[#666] leading-relaxed mb-4">
              The scenes are from{" "}
              <a href="https://github.com/kailashsr38/ascii-magic-art" target="_blank" rel="noopener noreferrer" className="text-[#aaa] hover:text-white underline underline-offset-4">ascii-magic-art</a>{" "}
              by <a href="https://www.ascii-magic.com/ascii" target="_blank" rel="noopener noreferrer" className="text-[#aaa] hover:text-white underline underline-offset-4">ASCII Magic</a>,
              released under the MIT license. Moodwave pre-renders 16-second loops of each piece and ships them
              inside the binary, so they work offline. This page plays the originals in your browser.
            </p>
            <div className="rounded-lg border border-white/[0.06] overflow-hidden bg-[#0b0c10]">
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img src="/screenshots/player-scene-dots.svg" alt="Campfire Under Stars playing behind the Moodwave player in the terminal" loading="lazy" decoding="async" className="block w-full h-auto" />
            </div>
          </div>
        </div>
      </section>
    </main>
  );
}
