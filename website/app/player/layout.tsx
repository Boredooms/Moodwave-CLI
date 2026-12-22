import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "The Player — Album Art, Animated Scenes & Controls",
  description:
    "Tour the Moodwave 2.1 terminal player: full-terminal album art, 17 animated scenes, six drawing styles, seven themes, mouse control and every keyboard shortcut.",
  alternates: {
    canonical: "https://www.moodwave-cli.xyz/player",
  },
  openGraph: {
    title: "The Moodwave Player — the whole terminal is the album art",
    description:
      "Full-terminal album art, 17 animated scenes, six drawing styles, seven themes and mouse control, all rendered in plain text.",
    url: "https://www.moodwave-cli.xyz/player",
  },
};

export default function PlayerLayout({ children }: { children: React.ReactNode }) {
  return <>{children}</>;
}
