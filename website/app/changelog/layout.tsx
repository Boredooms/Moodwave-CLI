import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Changelog — Version History, Timeline & Metrics",
  description:
    "Every Moodwave CLI release: v2.1.0 full-terminal album art, 17 animated scenes and auto-updates, the v2.0 Bubble Tea rebuild, and earlier versions.",
  alternates: {
    canonical: "https://www.moodwave-cli.xyz/changelog",
  },
  openGraph: {
    title: "Moodwave Changelog — Version History & Release Notes",
    description:
      "Full release history, interactive execution latency charts, binary footprint tracking, and detailed feature logs for Moodwave CLI.",
    url: "https://www.moodwave-cli.xyz/changelog",
  },
};

export default function ChangelogLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return <>{children}</>;
}
