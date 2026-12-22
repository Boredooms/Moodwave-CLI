import AsciiArt from "../components/AsciiArt";

export default function Loading() {
  return (
    <main
      style={{ background: "#080808", minHeight: "100vh" }}
      className="flex items-center justify-center px-6"
      aria-busy="true"
    >
      <div className="w-full max-w-md text-center">
        <AsciiArt piece="aurora-cabin-snowfall" alwaysAnimate />
        <p className="font-mono text-xs text-[#555] uppercase tracking-[0.2em] mt-6" role="status">
          Loading…
        </p>
      </div>
    </main>
  );
}
