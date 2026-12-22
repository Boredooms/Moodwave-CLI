#!/usr/bin/env node
/*
 * Pre-renders animated scenes from the MIT-licensed `ascii-magic-art` package
 * (https://www.ascii-magic.com/ascii, https://github.com/kailashsr38/ascii-magic-art)
 * into the compact .mws files Moodwave embeds (cli/internal/tui/scenes/).
 *
 *   cd cli/scripts/scenes
 *   npm install ascii-magic-art@1.1.0 --no-save
 *   node export.mjs                # all scenes below
 *   node export.mjs fuji-dawn-lake # just one
 *
 * Output format (.mws, big endian):
 *   "MWS1" | u16 cols | u16 rows | u8 fps | u16 frames | u8 paletteLen | paletteLen*3 RGB
 *   | gzip( for each frame: keyPlane(cols*rows) then levelPlane(cols*rows), each XOR-ed
 *           with the same plane of the previous frame )
 * key   = index into the palette (paletteLen = the piece's default ink)
 * level = 0..8 glyph coverage (0 empty, 8 solid), from the piece's own shade glyphs
 */
import fs from "node:fs";
import path from "node:path";
import zlib from "node:zlib";
import { fileURLToPath, pathToFileURL } from "node:url";

const HERE = path.dirname(fileURLToPath(import.meta.url));
const PKG = path.join(HERE, "node_modules", "ascii-magic-art");
const OUT = path.join(HERE, "..", "..", "internal", "tui", "scenes");

const SCENES = [
  "aurora-cabin-snowfall", "autumn-pagoda-maples", "campfire-under-stars", "desert-buttes-road",
  "desert-camp-milky-way", "floating-islands", "fuji-dawn-lake", "ganges-dawn", "golden-gate-fog",
  "moonlit-mausoleum", "orbit-window-earth", "rainforest-falls-mist", "rainforest-river-canoe",
  "red-rock-outback-dusk", "redwood-forest-light", "sea-torii-sunset", "slot-canyon-light",
];

const FPS = 10;        // playback rate stored in the file
const SECONDS = 16;    // length of the stored loop (the player cross-fades the seam)

const SHADE = { "▁": 1, "▂": 2, "▃": 3, "▄": 4, "▅": 5, "▆": 6, "▇": 7, "█": 8, "░": 2, "▒": 4, "▓": 6 };
const level = (ch) => (ch === " " ? 0 : SHADE[ch] ?? 8);

const wanted = process.argv.slice(2);
const list = wanted.length ? wanted : SCENES;
fs.mkdirSync(OUT, { recursive: true });

for (const slug of list) {
  const mod = await import(pathToFileURL(path.join(PKG, "pieces", slug + ".js")).href);
  const meta = mod.meta;
  const keys = Object.keys(meta.palette);
  const index = new Map(keys.map((k, i) => [k, i]));
  const pal = keys.map((k) => [1, 3, 5].map((i) => parseInt(meta.palette[k].slice(i, i + 2), 16)));
  const cols = meta.cols, rows = meta.rows, n = FPS * SECONDS;
  const draw = mod.default();

  const planes = cols * rows;
  const raw = Buffer.alloc(n * planes * 2);
  let prevK = Buffer.alloc(planes), prevL = Buffer.alloc(planes);
  for (let f = 0; f < n; f++) {
    const fr = draw(f / FPS);
    const text = fr.text.split("\n"), color = (fr.color ?? "").split("\n");
    const k = Buffer.alloc(planes), l = Buffer.alloc(planes);
    for (let y = 0; y < rows; y++) {
      const tr = [...(text[y] ?? "")], cr = color[y] ?? "";
      for (let x = 0; x < cols; x++) {
        const i = y * cols + x;
        l[i] = level(tr[x] ?? " ");
        const ck = cr[x] ?? " ";
        k[i] = index.has(ck) ? index.get(ck) : keys.length;
      }
    }
    const base = f * planes * 2;
    for (let i = 0; i < planes; i++) {
      raw[base + i] = k[i] ^ prevK[i];
      raw[base + planes + i] = l[i] ^ prevL[i];
    }
    prevK = k;
    prevL = l;
  }

  const head = Buffer.alloc(4 + 2 + 2 + 1 + 2 + 1 + pal.length * 3);
  let o = 0;
  head.write("MWS1", o); o += 4;
  head.writeUInt16BE(cols, o); o += 2;
  head.writeUInt16BE(rows, o); o += 2;
  head.writeUInt8(FPS, o); o += 1;
  head.writeUInt16BE(n, o); o += 2;
  head.writeUInt8(pal.length, o); o += 1;
  for (const c of pal) for (const v of c) head.writeUInt8(v, o++);
  const body = zlib.gzipSync(raw, { level: 9 });
  fs.writeFileSync(path.join(OUT, slug + ".mws"), Buffer.concat([head, body]));
  console.log(`${slug.padEnd(24)} ${cols}x${rows} ${n} frames  ${(head.length + body.length) / 1024 | 0} KB`);
}
