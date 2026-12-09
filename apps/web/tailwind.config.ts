import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./app/**/*.{ts,tsx}",
    "./components/**/*.{ts,tsx}",
    "./lib/**/*.{ts,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        paper: "var(--paper)",
        ink: "var(--ink)",
        pen: "var(--pen)",
        ruled: "var(--ruled)",
        margin: "var(--margin)",
        verified: "var(--verified)",
        muted: "var(--muted)",
        panel: "var(--panel)",
      },
      fontFamily: {
        serif: ["var(--font-garamond)", "Georgia", "serif"],
        hand: ["var(--font-caveat)", "cursive"],
      },
      maxWidth: {
        measure: "68ch",
        shell: "1120px",
      },
      spacing: {
        1: "8px",
        2: "16px",
        3: "24px",
        4: "32px",
        5: "40px",
        6: "48px",
        8: "64px",
        10: "80px",
        12: "96px",
        16: "128px",
      },
    },
  },
  plugins: [],
};

export default config;
