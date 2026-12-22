// Type declaration for the <ascii-art> custom element provided by
// https://www.ascii-magic.com/ascii/ascii.js
import type { DetailedHTMLProps, HTMLAttributes } from "react";

type AsciiArtAttributes = DetailedHTMLProps<HTMLAttributes<HTMLElement>, HTMLElement> & {
  piece: string;
  look?: string;
  size?: string | number;
  still?: boolean | "";
  "dot-size"?: string | number;
};

declare module "react" {
  namespace JSX {
    interface IntrinsicElements {
      "ascii-art": AsciiArtAttributes;
    }
  }
}
