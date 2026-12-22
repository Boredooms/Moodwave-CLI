import { MetadataRoute } from "next";

const baseUrl = "https://www.moodwave-cli.xyz";

// lastModified is the date the page's content last changed. Keep these real:
// a sitemap that marks every page as modified on every build teaches search
// engines to ignore lastmod entirely. Update a date when you edit that page.
const pages: { path: string; updated: string; priority: number; changeFrequency: "daily" | "weekly" | "monthly" }[] = [
  { path: "", updated: "2026-12-22", priority: 1, changeFrequency: "weekly" },
  { path: "/player", updated: "2026-12-22", priority: 0.9, changeFrequency: "monthly" },
  { path: "/docs", updated: "2026-12-22", priority: 0.9, changeFrequency: "monthly" },
  { path: "/troubleshooting", updated: "2026-12-22", priority: 0.8, changeFrequency: "monthly" },
  { path: "/scenes", updated: "2026-12-22", priority: 0.7, changeFrequency: "monthly" },
  { path: "/changelog", updated: "2026-12-22", priority: 0.7, changeFrequency: "weekly" },
  { path: "/launch", updated: "2026-09-03", priority: 0.3, changeFrequency: "monthly" },
];

export default function sitemap(): MetadataRoute.Sitemap {
  return pages.map((p) => ({
    url: `${baseUrl}${p.path}`,
    lastModified: new Date(p.updated),
    changeFrequency: p.changeFrequency,
    priority: p.priority,
  }));
}
