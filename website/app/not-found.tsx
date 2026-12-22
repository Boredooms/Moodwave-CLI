import Link from "next/link";
import AsciiArt from "../components/AsciiArt";

export const metadata = {
  title: "Page not found",
  description: "This page does not exist. Go back to Moodwave, the terminal music player that matches your coding mood.",
  // A 404 must not point search engines at another URL as its canonical.
  alternates: { canonical: null },
};

export default function NotFound() {
  return (
    <main
      style={{ background: "#080808", minHeight: "100vh" }}
      className="flex items-center justify-center px-6 py-16"
    >
      <div className="w-full max-w-xl text-center">
        <AsciiArt piece="campfire-under-stars" alwaysAnimate />
        <h1
          className="font-mono font-semibold text-white mt-8 mb-3"
          style={{ fontSize: "clamp(1.6rem, 4vw, 2.4rem)", letterSpacing: "-0.03em" }}
        >
          404 — nothing here
        </h1>
        <p className="text-[#666] leading-relaxed mb-8">
          This page wandered off. The fire is still warm, though.
        </p>
        <Link
          href="/"
          className="font-mono text-sm text-[#888] hover:text-white transition-colors duration-200"
        >
          ← Back to Moodwave
        </Link>
      </div>
    </main>
  );
}
