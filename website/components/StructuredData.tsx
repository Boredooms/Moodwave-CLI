import { FAQS } from "../lib/faq";

export function GlobalJsonLd() {
  const baseUrl = "https://www.moodwave-cli.xyz";

  // 1. WebSite Schema (Enables Google Brand Search & Sitelinks Searchbox)
  const websiteSchema = {
    "@context": "https://schema.org",
    "@type": "WebSite",
    "@id": `${baseUrl}/#website`,
    url: baseUrl,
    name: "Moodwave",
    alternateName: ["Moodwave CLI", "Moodwave-CLI", "Moodwave Terminal Music"],
    description:
      "Moodwave scans your codebase, infers your working mood, and streams perfectly matched music right in your terminal. CLI-first, lightweight, open source.",
    publisher: {
      "@id": `${baseUrl}/#organization`,
    },
    inLanguage: "en-US",
  };

  // 2. Organization Schema (Enables Google Knowledge Graph & Social Verification)
  const organizationSchema = {
    "@context": "https://schema.org",
    "@type": "Organization",
    "@id": `${baseUrl}/#organization`,
    name: "Moodwave",
    url: baseUrl,
    logo: `${baseUrl}/logo.svg`,
    sameAs: [
      "https://github.com/Boredooms/Moodwave-CLI",
      "https://www.linkedin.com/company/moodwave-cli/",
    ],
    description: "Open source terminal-native developer mood music companion.",
  };

  // 3. SoftwareApplication Schema (Enables Google Software Rich Cards)
  const softwareAppSchema = {
    "@context": "https://schema.org",
    "@type": "SoftwareApplication",
    "@id": `${baseUrl}/#software`,
    name: "Moodwave CLI",
    operatingSystem: "Windows, macOS, Linux",
    applicationCategory: "DeveloperApplication",
    applicationSubCategory: "Terminal Music Player & Workspace Productivity",
    softwareVersion: "v2.1.0",
    offers: {
      "@type": "Offer",
      price: "0",
      priceCurrency: "USD",
      availability: "https://schema.org/InStock",
    },
    downloadUrl: "https://github.com/Boredooms/Moodwave-CLI/releases",
    softwareRequirements: "None — single native binary; ffplay and yt-dlp are downloaded automatically if missing",
    fileSize: "10MB",
    license: "https://opensource.org/licenses/MIT",
    isAccessibleForFree: true,
    screenshot: `${baseUrl}/screenshots/player-photo.svg`,
    releaseNotes: `${baseUrl}/changelog`,
    author: {
      "@id": `${baseUrl}/#organization`,
    },
    featureList: [
      "Codebase mood analysis across 10 developer moods",
      "Full-terminal album art and 17 animated scenes",
      "Six drawing styles: Photo, Dots, Braille, CRT, ASCII, Duotone",
      "Streaming from YouTube, Jamendo and Radio Browser with no API keys",
      "Seven themes, mouse control and seeking",
      "Automatic, checksum-verified self-updates and yt-dlp refresh",
      "Native binaries for Windows, macOS and Linux",
    ],
  };

  // 4. SiteNavigationElement Schema (Enables Google Multi-Tier Sitelinks)
  const navigationSchema = {
    "@context": "https://schema.org",
    "@type": "ItemList",
    itemListElement: [
      {
        "@type": "SiteNavigationElement",
        position: 1,
        name: "Docs",
        description: "Platform setup guides, command reference, and audio backends.",
        url: `${baseUrl}/docs`,
      },
      {
        "@type": "SiteNavigationElement",
        position: 2,
        name: "Changelog",
        description: "Release history, interactive performance metrics, and version timeline.",
        url: `${baseUrl}/changelog`,
      },
      {
        "@type": "SiteNavigationElement",
        position: 3,
        name: "Features",
        description: "Codebase mood scan, recommendation engine, and terminal visualizers.",
        url: `${baseUrl}/#features`,
      },
      {
        "@type": "SiteNavigationElement",
        position: 4,
        name: "Installation",
        description: "Zero-dependency single-line installation for Windows, macOS, and Linux.",
        url: `${baseUrl}/#install`,
      },
      {
        "@type": "SiteNavigationElement",
        position: 5,
        name: "Architecture",
        description: "Decoupled 5-layer architecture from scanner to Bubble Tea TUI.",
        url: `${baseUrl}/#architecture`,
      },
      {
        "@type": "SiteNavigationElement",
        position: 6,
        name: "Player",
        description: "Full-terminal album art, 17 animated scenes, drawing styles and controls.",
        url: `${baseUrl}/player`,
      },
      {
        "@type": "SiteNavigationElement",
        position: 7,
        name: "Scenes",
        description: "Gallery of the 17 animated ASCII scenes and the mood each one plays for.",
        url: `${baseUrl}/scenes`,
      },
      {
        "@type": "SiteNavigationElement",
        position: 8,
        name: "Troubleshooting",
        description: "Fixes for songs that will not play, missing audio and update problems.",
        url: `${baseUrl}/troubleshooting`,
      },
    ],
  };

  return (
    <>
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: JSON.stringify(websiteSchema) }}
      />
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: JSON.stringify(organizationSchema) }}
      />
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: JSON.stringify(softwareAppSchema) }}
      />
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: JSON.stringify(navigationSchema) }}
      />
    </>
  );
}

export function FAQJsonLd() {
  const faqSchema = {
    "@context": "https://schema.org",
    "@type": "FAQPage",
    mainEntity: FAQS.map((f) => ({
      "@type": "Question",
      name: f.q,
      acceptedAnswer: { "@type": "Answer", text: f.a },
    })),
  };
  return (
    <script
      type="application/ld+json"
      dangerouslySetInnerHTML={{ __html: JSON.stringify(faqSchema) }}
    />
  );
}

export function BreadcrumbsJsonLd({
  items,
}: {
  items: { name: string; url: string }[];
}) {
  const schema = {
    "@context": "https://schema.org",
    "@type": "BreadcrumbList",
    itemListElement: items.map((item, index) => ({
      "@type": "ListItem",
      position: index + 1,
      name: item.name,
      item: item.url,
    })),
  };

  return (
    <script
      type="application/ld+json"
      dangerouslySetInnerHTML={{ __html: JSON.stringify(schema) }}
    />
  );
}
