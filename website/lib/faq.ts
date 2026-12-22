// Single source for the FAQ: rendered by components/FAQ.tsx and emitted as
// FAQPage structured data by components/StructuredData.tsx, so the visible
// answers and the schema can never disagree.

export interface FaqItem {
  q: string;
  a: string;
}

export const FAQS: FaqItem[] = [
  {
    q: "What is Moodwave?",
    a: "Moodwave is a free, open-source terminal music player for developers. It scans the repository you are working in, infers one of ten moods (such as focused, debugging or late-night) from code and git signals, and streams matching music in your terminal, with the song's album art or an animated scene filling the window.",
  },
  {
    q: "Is it heavy? Will it slow down my machine?",
    a: "No. Moodwave is a single compiled Go binary of about 10 MB with no background service. It only runs while you use it, plays audio through ffplay or mpv, and does not cache audio files.",
  },
  {
    q: "Does it work on Windows, macOS and Linux?",
    a: "Yes. There are native builds for Windows, macOS (Intel and Apple Silicon) and Linux (x64, ARM64, ARM). The one-line installers put the binary on your PATH, and the first run downloads ffplay and yt-dlp if they are missing.",
  },
  {
    q: "What music sources does it use? Do I need an API key?",
    a: "YouTube (resolved with yt-dlp), Jamendo's Creative Commons catalogue and the Radio Browser directory of internet radio stations. No API keys or accounts are needed.",
  },
  {
    q: "How does Moodwave stay up to date?",
    a: "When it starts, Moodwave checks GitHub for a newer release and installs it in the background after verifying its SHA-256 checksum; the new version runs from the next launch. It also refreshes its own copy of yt-dlp when it is more than 14 days old. Turn this off with \"auto_update\": false in the config or MOODWAVE_NO_AUTO_UPDATE=1.",
  },
  {
    q: "A song won't play. What should I do?",
    a: "Run moodwave doctor. It checks your audio player, yt-dlp, music sources and Moodwave itself, and automatically installs anything missing and updates yt-dlp and Moodwave. An outdated yt-dlp is the most common reason YouTube streams fail.",
  },
  {
    q: "Is the download safe?",
    a: "Every release binary is built by GitHub Actions from the tagged source, smoke-tested on real Windows, macOS and Linux machines, and published with a checksums.txt file and signed build provenance you can check with gh attestation verify.",
  },
  {
    q: "Does it store music or send my code anywhere?",
    a: "No. Audio is streamed, not saved. The mood scan runs locally and only reads file and git statistics; nothing about your code is uploaded.",
  },
];
