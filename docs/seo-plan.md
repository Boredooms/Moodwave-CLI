# Moodwave website — SEO audit and plan

Site: https://www.moodwave-cli.xyz · Audit date: 2026-12-22 · Release: v2.1.0

## Assumptions (the brief's placeholders were not filled in)

| Input | Assumed | Confirm |
|---|---|---|
| Audience / location | Global, English-speaking developers (individual users, B2C-style dev tool) | Yes |
| Primary goals | Installs (release downloads), GitHub stars, citations in AI answers | Yes |
| Competitors | Peer set, **not verified as search competitors**: `spotify-player`, `ncspot`, `cmus`, `musikcube`, `termusic` (open-source terminal music players) | Replace with real SERP competitors |
| Data | No Search Console export, analytics or backlink data was provided | — |

## How this audit was done

- Crawled the **local production build** (`next build && next start`) of every route: status, title, meta description, canonical, robots, headings, JSON-LD, images and alt text.
- Ran **Lighthouse 12** (simulated mobile, throttled) on six pages, before and after the fixes.
- Read the source of `robots.ts`, `sitemap.ts`, the metadata, the structured data, `llms.txt` and the middleware.

These are lab numbers from localhost, not field data or live rankings.

### Lighthouse, before → after this change

| Page | Performance | LCP | TBT | Accessibility | SEO |
|---|---|---|---|---|---|
| `/` | 68 → 89 | 6.0 s → 3.5 s | 420 → 180 ms | 92 → 96 | 100 |
| `/player` (new) | 82 → 91 | 4.7 s → 3.4 s | 130 → 80 ms | 93 → 96 | 100 |
| `/docs` | 78 → 91 | 5.2 s → 3.2 s | 200 → 160 ms | 92 → 96 | 100 |
| `/changelog` | 77 → 90 | 4.4 s → 3.5 s | 180 → 130 ms | 98 → 100 | 100 |
| `/troubleshooting` (new) | 92 | 3.1 s | 140 ms | 96 | 100 |
| `/scenes` (new) | 65 | 3.1 s | 2,970 ms | 96 | 100 |

CLS was 0–0.006 everywhere.

---

## 1. Technical and indexability

Status legend: ✅ fixed in this change · ⬜ to do.

| # | Finding (evidence) | Type | Status |
|---|---|---|---|
| T1 | Above-the-fold text was rendered at opacity 0 until JavaScript hydrated (`FadeIn`, `SplitText`). The LCP element on `/` was the hero paragraph behind a 1.5 s delay, giving LCP 6.0 s | MECHANICAL | ✅ Content now renders visible in the HTML; only below-the-fold content animates |
| T2 | `/docs` rendered only the active platform tab. macOS and Linux install commands (`install.sh`, `brew`, `apt`) were absent from the HTML | MECHANICAL | ✅ All panels are in the HTML, inactive ones `hidden`, with `tablist`/`tab`/`tabpanel` roles |
| T3 | `SplitText` used `aria-label` on a `<span>` (prohibited), so headings had no accessible name | MECHANICAL | ✅ Headings are plain text in the HTML. The H1 text appears exactly once (verified by crawl) |
| T4 | The home H1 extracted as "It scans.It infers.It plays." (no spaces) | MECHANICAL | ✅ |
| T5 | The 404 page carried `canonical: /` | MECHANICAL | ✅ Canonical removed, specific description; still `noindex` with status 404 |
| T6 | The sitemap stamped every URL with the build time, so `lastmod` was untrustworthy and the new pages were missing | MECHANICAL | ✅ Real per-page dates; `/player`, `/scenes` and `/troubleshooting` added; `/launch` priority lowered |
| T7 | The expired launch-gate middleware (unlock date 2026-09-03) still ran on every request | MECHANICAL | ✅ Removed; no behaviour change |
| T8 | `llms.txt` / `llms-full.txt` described moods that don't exist (`chill`, `flow`, `ambient`), with invented tempo ranges, plus outdated features | MECHANICAL | ✅ Rewritten from `internal/mood/engine.go`; v2.1 features and new pages added |
| T9 | The FAQ answers existed twice (visible FAQ and FAQPage JSON-LD) and had drifted; one answer was outdated ("Media.SoundPlayer") | MECHANICAL | ✅ Single source `lib/faq.ts` feeds both; answers rewritten for v2.1 |
| T10 | SoftwareApplication schema was outdated (8.2 MB, "20+ visualizers") | MECHANICAL | ✅ Updated; added `license`, `isAccessibleForFree`, `screenshot`, `releaseNotes` |
| T11 | SoftwareApplication has no `aggregateRating`/`review`, which Google's software rich result needs | DECISION | ⬜ Only add real ratings (for example from a review platform). Never invent them |
| T12 | `/scenes` has 2.97 s TBT from the third-party ASCII Magic renderer (`player.js`, about 2.8 s of CPU) | DECISION | ⬜ The script is already deferred to idle time and pieces mount within 120 px of the viewport. Further option: show a static image and play on hover or click |
| T13 | Low colour contrast (`#444`/`#555`/`#666` on `#080808`, ratios 1.6–3.5:1) fails WCAG AA on every page | DECISION | ⬜ Raise body text to ≥ `#8a8a8a` and small labels to ≥ `#777`. This is a brand palette change |
| T14 | The home page ships about 568 KB with an estimated 143 KB of unused JS (framer-motion, gsap, lenis) | DECISION | ⬜ Drop gsap if unused, load Lenis only on desktop, keep `"use client"` to leaf components |
| T15 | Repo docs linked to `moodwave-cli.vercel.app` | MECHANICAL | ✅ Links now use the canonical domain. ⬜ Check in Vercel that `*.vercel.app` and the apex domain 308-redirect to `https://www.moodwave-cli.xyz` |
| T16 | `/launch` is indexed with an expired "countdown to September 3, 2026" | DECISION | ⬜ 301 to `/`, or rewrite it as a launch announcement |
| T17 | robots.txt allows everything and points at the sitemap | — | OK |
| T18 | All pages return 200 with self-referencing canonicals, one H1, and alt text on every image | — | OK (verified by crawl) |

## 2. On-page and architecture

**Heading structure.** Every page now has exactly one H1 naming the topic, one H2 per section, and H3 for cards and items. `/changelog` skipped from H1 to H3; that's ✅ fixed.

**Titles and descriptions.** The pages I wrote are within 160 characters. For the existing pages:

| Page | Current | Recommendation (DECISION — copy) |
|---|---|---|
| `/` title | Moodwave — Terminal Mood Music Companion (40) | **Moodwave — Terminal Music Player That Matches Your Code's Mood** (≈62) |
| `/` description | 179 chars, truncates | **Free, open-source terminal music player. Scans your repo, picks one of 10 coding moods and plays matching music with full-screen album art.** (≈150) |
| `/` H1 | It scans. It infers. It plays. (no keyword) | **Music for coding, matched to your repo's mood**, keeping the tagline as an eyebrow |
| `/docs` H1 | Docs | **Install Moodwave on Windows, macOS & Linux** |

**Internal linking hubs.**

| Hub | Links out to |
|---|---|
| `/player` | Product hub: scenes, docs, changelog |
| `/docs` | Setup hub: player, troubleshooting |
| `/troubleshooting` | Support hub: docs, changelog, GitHub issues |

The footer now links all hubs on every page, and the nav gained "Player".

**Cannibalization risks.**

| Pages | Risk | Mitigation |
|---|---|---|
| `/docs` ↔ `/troubleshooting` | Both mention `moodwave doctor` | `/docs` stays the reference and `/troubleshooting` stays problem → fix; they cross-link |
| Home gallery ↔ `/scenes` | Same scenes | Home now shows 5 plus a "See all 17" link |
| GitHub README ↔ site | Both rank for brand queries | Expected; keep the README pointing at the site |

## 3. Keyword and prompt strategy

There is no volume data, so these are opportunity groups to validate in Search Console and a keyword tool.

| Intent | Opportunities | Target page |
|---|---|---|
| Informational | music for coding, best music to code to, focus music for programming, debugging music, lofi for programmers, ascii art in terminal, album art in terminal, terminal animations | `/moods/*` (new), `/scenes`, `/player` |
| Commercial | best terminal music player, cli music player, terminal music player windows/mac/linux, spotify in terminal alternative, youtube music in terminal, ncspot / cmus / spotify-player alternative | `/compare` (new), `/player`, home |
| Transactional | install moodwave, moodwave download, terminal music player install windows, `brew install` music player cli | `/docs`, `/install/*` (new) |
| Support (long tail) | yt-dlp 403 forbidden, youtube audio not playing terminal, ffplay not found, update cli binary automatically | `/troubleshooting` |

**Prompts people ask AI tools** (aim to be the cited source):

- "What's a good terminal music player for programmers?"
- "Is there a CLI that plays music based on what I'm coding?"
- "How can I listen to YouTube music from the terminal without a browser?"
- "Best open-source alternative to Spotify for the command line?"
- "Compare ncspot vs cmus vs spotify-player."
- "Can a terminal show album art?"
- "What music should I listen to while debugging?"
- "How do I fix yt-dlp 403 errors?"
- "Is moodwave safe to install on Windows/Mac?"

To be citable, keep answers factual and self-contained (`llms.txt`, FAQ, `/troubleshooting`), and include version numbers and dates.

## 4. Content and authority roadmap

| # | Page / update | Angle |
|---|---|---|
| C1 | `/compare` — Moodwave vs spotify-player vs ncspot vs cmus vs musikcube | An honest feature matrix (sources, accounts needed, album art, mood detection, platforms, licence) and "when to pick which". Captures commercial "alternative" queries |
| C2 | `/moods` hub + 10 pages (`/moods/debugging`, …) | For each mood: the real tempo range and tags from the engine, the signals that trigger it, its scene, and example tracks or queries. Captures "music for X" informational queries |
| C3 | `/install/windows`, `/install/macos`, `/install/linux` | Platform-specific steps, audio backends, verification (checksums, attestations), SmartScreen/Gatekeeper notes |
| C4 | Engineering article: "Drawing album art in a terminal: half blocks, braille and halftone" | Linkable technical piece with the SVG screenshots; pitch to Hacker News (Show HN), lobste.rs, r/golang, r/commandline |
| C5 | Turn `/launch` into a "What's new in 2.1" landing page (or 301 it) | Reuses an already-indexed URL instead of leaving stale content |

**Link and digital PR targets** (realistic, free, topical):
- awesome-go (Audio & Music)
- awesome-tuis
- the Bubble Tea "built with" list (charmbracelet)
- terminals-are-sexy
- AlternativeTo (as an alternative to the CLI players above)
- Product Hunt
- a dev.to or Hashnode cross-post of C4
- the ASCII Magic showcase (credit already given, so ask for a link back)
- Homebrew tap, Scoop bucket and winget manifest (distribution plus authority)

**UGC:** GitHub Discussions threads such as "Share your repo's mood" and "Request a scene".

## 5. Prioritized execution plan

**Quick wins (0–30 days)**
1. ✅ Done in this change: T1–T10, T15 (links) and the heading fix. Deploy it.
2. Submit `sitemap.xml` in Search Console and request indexing for `/player`, `/scenes`, `/troubleshooting`.
3. In Vercel, 308-redirect `*.vercel.app` and the apex domain to `www` (T15).
4. Apply the home title, description and H1 rewrite (DECISION, section 2).
5. Decide T16 (`/launch`) and T13 (contrast).
6. Submit to awesome-go, awesome-tuis and AlternativeTo.

**Medium term (30–90 days)**
1. Publish C1 `/compare` and C3 `/install/*`.
2. Publish C4 and launch it on Show HN / lobste.rs / Reddit.
3. Trim client JS (T14); consider click-to-play on `/scenes` (T12).
4. Publish Homebrew, Scoop and winget manifests.

**Long term (90+ days)**
1. Build C2, the `/moods/*` cluster.
2. Earn real reviews for software rich results (T11).
3. Refresh content each release (changelog, `llms.txt`, sitemap dates).
4. Track AI citations by asking the prompts in section 3 quarterly.

## What I could not check

- **The live site:** the crawl and Lighthouse ran on a local production build, without Vercel's CDN, headers, redirects or real network latency.
- **Search data:** Search Console (indexing status, queries, clicks, CTR, coverage errors) and Google Analytics.
- **Field Core Web Vitals:** CrUX and real-user data. Lighthouse numbers are lab estimates.
- **Market data:** rankings, keyword volumes, backlinks, domain authority and competitor SERPs. The peer set is unverified.
- **Domain behaviour:** whether `moodwave-cli.vercel.app` or the apex domain still serves duplicate content.
- **Rich results and previews:** Google's Rich Results Test (FAQPage / SoftwareApplication eligibility) and social preview cards.
- **AI answers:** how AI assistants currently answer the prompts above, or whether they cite the site.
