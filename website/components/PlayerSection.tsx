"use client";

import PlayerShowcase from "./PlayerShowcase";
import SplitText from "./ui/SplitText";
import FadeIn from "./ui/FadeIn";

/** Home-page section introducing the v2.1.0 player. */
export default function PlayerSection() {
  return (
    <section className="divider section-pad" id="player">
      <div className="container-page">
        <div className="mb-14 grid lg:grid-cols-[1fr_auto] gap-6 items-end">
          <div>
            <p className="font-mono text-xs text-[#444] uppercase tracking-[0.2em] mb-4">
              <SplitText text="The player · new in v2.1.0" by="chars" delay={0.1} stagger={0.02} />
            </p>
            <h2
              className="font-mono font-semibold text-white mb-4"
              style={{ fontSize: "clamp(1.4rem, 2.5vw, 2rem)", letterSpacing: "-0.025em" }}
            >
              <SplitText text="The whole terminal is the album art." by="words" delay={0.25} />
            </h2>
            <p className="text-[#666] max-w-2xl leading-relaxed">
              The song&apos;s cover, or one of 17 animated scenes picked for your mood, fills the
              window edge to edge. A glass panel on top holds the title, a progress bar you can
              click to seek, and buttons you can click or drive from the keyboard. Six drawing
              styles, seven themes, all of it rendered in plain text.
            </p>
          </div>
          <FadeIn delay={0.3}>
            <a
              href="/player"
              className="font-mono text-sm text-[#888] hover:text-white transition-colors duration-200 whitespace-nowrap"
            >
              Tour the player →
            </a>
          </FadeIn>
        </div>

        <FadeIn delay={0.2} y={24}>
          <PlayerShowcase />
        </FadeIn>
      </div>
    </section>
  );
}
