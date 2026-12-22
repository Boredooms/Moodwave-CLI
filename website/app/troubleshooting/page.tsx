import type { Metadata } from "next";
import Nav from "../../components/Nav";
import { BreadcrumbsJsonLd } from "../../components/StructuredData";

export const metadata: Metadata = {
  title: "Troubleshooting — Songs Not Playing, No Audio & Updates",
  description:
    "Fix Moodwave fast: YouTube songs that won't play (yt-dlp 403), no sound, updates that didn't install, SmartScreen or Gatekeeper prompts, display issues.",
  alternates: { canonical: "https://www.moodwave-cli.xyz/troubleshooting" },
  openGraph: {
    title: "Moodwave Troubleshooting",
    description: "Fixes for songs that won't play, missing audio, updates and terminal display problems.",
    url: "https://www.moodwave-cli.xyz/troubleshooting",
  },
};

interface Problem {
  id: string;
  title: string;
  intro: string;
  steps: React.ReactNode[];
}

const code = (s: string) => (
  <code className="font-mono text-[0.8rem] text-white bg-white/[0.06] border border-white/[0.08] rounded px-1.5 py-0.5">{s}</code>
);

const problems: Problem[] = [
  {
    id: "songs-wont-play",
    title: "Songs won't play or skip straight to the next track",
    intro:
      "Almost always an outdated yt-dlp. YouTube changes how it serves audio every few weeks; an old yt-dlp then gets a 403 error and the stream fails.",
    steps: [
      <>Run {code("moodwave doctor")}. It shows the yt-dlp version and age, and updates it automatically when it is more than 14 days old.</>,
      <>Moodwave also refreshes its own yt-dlp copy in the background when the player starts, and retries a failed track once with a freshly resolved link.</>,
      <>If yt-dlp was installed by a package manager, update it there: {code("pip install -U yt-dlp")}, {code("brew upgrade yt-dlp")} or {code("winget upgrade yt-dlp")}.</>,
      <>If one video keeps failing, press {code("N")}: after three failures in a row Moodwave moves on by itself.</>,
    ],
  },
  {
    id: "no-sound",
    title: "No sound",
    intro: "Moodwave plays audio through ffplay (or mpv if you have it).",
    steps: [
      <>Run {code("moodwave doctor")}. If ffplay is missing, it downloads it automatically.</>,
      <>Check that the track is actually playing: the player header shows {code("▶ PLAYING")} and the time advances.</>,
      <>Check your system output device and volume; Moodwave uses the default device.</>,
      <>To force a backend, set {code("MOODWAVE_BACKEND=mpv")} (or {code("ffplay")}).</>,
    ],
  },
  {
    id: "updates",
    title: "An update didn't install, or I'm still on the old version",
    intro:
      "Moodwave installs new releases in the background when it starts, after checking the download against the published SHA-256 checksum. The new version runs from the next launch.",
    steps: [
      <>Quit and start {code("moodwave")} again, then check {code("moodwave --version")}.</>,
      <>Run {code("moodwave doctor")} or {code("moodwave update")} to install the latest release right away and see any error.</>,
      <>If the binary lives in a protected folder (for example {code("/usr/local/bin")}), Moodwave can&apos;t replace itself without permission. Re-run the installer, or update with {code("sudo moodwave update")}.</>,
      <>Automatic updates are off if you set {code("\"auto_update\": false")} in the config or {code("MOODWAVE_NO_AUTO_UPDATE=1")}.</>,
    ],
  },
  {
    id: "security-warning",
    title: "Windows SmartScreen or macOS Gatekeeper warns about the download",
    intro:
      "Operating systems warn about downloads that are not yet widely known or not signed with a paid certificate. You can check that a file is genuine before running it.",
    steps: [
      <>Prefer the one-line installers: they download with {code("curl")} / PowerShell, which does not add the browser&apos;s quarantine flag.</>,
      <>Check the checksum: {code("sha256sum -c checksums.txt --ignore-missing")} (the file is attached to every release).</>,
      <>Check the build provenance: {code("gh attestation verify moodwave-<platform> -R Boredooms/Moodwave-CLI")} proves the file was built by the project&apos;s GitHub Actions workflow from the tagged source.</>,
      <>On macOS, for a file downloaded in a browser: {code("xattr -d com.apple.quarantine ./moodwave-darwin-arm64")}.</>,
    ],
  },
  {
    id: "display",
    title: "Borders, symbols or art look misaligned",
    intro: "The player draws with Unicode block, braille and box-drawing characters in 24-bit colour.",
    steps: [
      <>Use a modern terminal: Windows Terminal, iTerm2, WezTerm, kitty, Alacritty or GNOME Terminal.</>,
      <>Use a monospace font with box-drawing and braille glyphs (for example JetBrains Mono, Cascadia Code, Fira Code).</>,
      <>Use a window of at least 80 columns by 24 rows. Below 14 rows the playback panel hides itself; press {code("F")} to show or hide it at any size.</>,
      <>Inside tmux, enable true colour: {code("set -g default-terminal \"tmux-256color\"")} and {code("set -ga terminal-overrides \",*:Tc\"")}.</>,
    ],
  },
  {
    id: "mouse",
    title: "Mouse clicks don't do anything",
    intro: "Moodwave turns on terminal mouse reporting when the player starts.",
    steps: [
      <>Inside tmux, enable the mouse with {code("set -g mouse on")}.</>,
      <>Some terminals need mouse reporting enabled in their settings; every action also has a key (see the <a className="text-[#aaa] hover:text-white underline underline-offset-4" href="/player">player controls</a>).</>,
      <>To select text while the player is open, hold {code("Shift")} while dragging.</>,
    ],
  },
];

export default function TroubleshootingPage() {
  return (
    <main style={{ background: "#080808", minHeight: "100vh", color: "#fff", paddingBottom: 100 }}>
      <BreadcrumbsJsonLd
        items={[
          { name: "Home", url: "https://www.moodwave-cli.xyz" },
          { name: "Troubleshooting", url: "https://www.moodwave-cli.xyz/troubleshooting" },
        ]}
      />
      <Nav version="v2.1.0" />

      <header className="pt-28 md:pt-32 pb-12 border-b border-white/[0.05]">
        <div className="container-page max-w-3xl">
          <p className="font-mono text-xs text-[#555] uppercase tracking-[0.2em] mb-4">Help</p>
          <h1 className="font-mono font-semibold text-white tracking-tight leading-tight mb-5" style={{ fontSize: "clamp(2rem, 5vw, 3rem)" }}>
            Troubleshooting Moodwave
          </h1>
          <p className="text-[#666] leading-relaxed mb-6">
            Start with {code("moodwave doctor")}. It checks your terminal, audio player, yt-dlp, music sources and
            Moodwave itself, and applies the safe fixes on its own: it installs missing helpers and updates
            yt-dlp and Moodwave. Use {code("moodwave doctor --no-fix")} to only see the report.
          </p>
          <nav aria-label="Problems" className="flex flex-wrap gap-2">
            {problems.map((p) => (
              <a key={p.id} href={`#${p.id}`} className="font-mono text-xs text-[#888] hover:text-white border border-white/[0.08] hover:border-white/[0.2] rounded-md px-3 py-1.5 transition-colors">
                {p.title.split(",")[0].split(" or ")[0]}
              </a>
            ))}
          </nav>
        </div>
      </header>

      <div className="container-page max-w-3xl">
        {problems.map((p) => (
          <section key={p.id} id={p.id} className="py-12 border-b border-white/[0.05] scroll-mt-20">
            <h2 className="font-mono font-semibold text-white text-lg md:text-xl mb-3">{p.title}</h2>
            <p className="text-[#777] leading-relaxed mb-5">{p.intro}</p>
            <ol className="space-y-3 list-decimal pl-5 marker:text-[#444] marker:font-mono">
              {p.steps.map((s, i) => (
                <li key={i} className="text-[#999] leading-relaxed pl-1">{s}</li>
              ))}
            </ol>
          </section>
        ))}

        <section className="py-12">
          <h2 className="font-mono font-semibold text-white text-lg md:text-xl mb-3">Still stuck?</h2>
          <p className="text-[#777] leading-relaxed">
            Open an issue on{" "}
            <a href="https://github.com/Boredooms/Moodwave-CLI/issues" target="_blank" rel="noopener noreferrer" className="text-[#aaa] hover:text-white underline underline-offset-4">GitHub</a>{" "}
            with the output of {code("moodwave doctor --no-fix")} and {code("moodwave --version")}. See also the{" "}
            <a href="/docs" className="text-[#aaa] hover:text-white underline underline-offset-4">docs</a> and the{" "}
            <a href="/changelog" className="text-[#aaa] hover:text-white underline underline-offset-4">changelog</a>.
          </p>
        </section>
      </div>
    </main>
  );
}
