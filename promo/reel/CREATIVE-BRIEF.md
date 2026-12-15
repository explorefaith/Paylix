# SwipPay — Promotional Motion Reel · Creative Brief

**Deliverable:** `swippay-reel-1080x1920.mp4` — 1080×1920 vertical, 30 fps, 21.0 s, H.264 + AAC,
burned-in captions (sound-off safe), gentle synthesized music + SFX. Made for Reels / TikTok / Shorts.
**Status of product claims:** SwipPay is an early-development preview. The reel is demonstrative only —
no testimonials, counts, or launch claims. All data shown is the labeled example (`FAKE12345A`).

## Concept (locked by design panel)
**“SMS → Verified: One Morph.”** One continuous ruled-notebook paper world. A payment SMS lands,
a pen highlights the two values that matter, those values travel onto ruled ledger lines, the store's
API answers, and a green VERIFIED stamp slams down — the only saturated colour in the film.
Cold-open hook grafted in: *“Looks paid. Is it real — before you ship?”*

## Style direction
Calm, hand-made ink on paper — the anti-neon-fintech look, matching the live site's notebook world.
Paper #f7f2e8 fills the frame; cards are simple ink sketches taped to the page; a single red margin
line #a64a2f runs down the left edge through every beat; ruled lines #e6dcc9 stagger in like a page
being ruled. Subtle paper grain, ≤8px camera drift, hand-paced ease-outs (300–700ms strokes).
Verified green #2c6b4d is **reserved**: absent until the stamp (plus a tiny reprise on the end card),
so colour alone becomes the memory of “verified”.

## Palette (from site tokens)
| Token | Hex | Role |
|---|---|---|
| paper | #f7f2e8 | background |
| surface | #fffcf5 | cards / pills / captions |
| panel | #efe7d8 | ledger wash |
| ink | #26231e | primary text & strokes |
| pen | #8a5c33 | hand-drawn strokes, margin notes |
| ruled | #e6dcc9 | ruled lines |
| margin | #a64a2f | margin line, cross-outs |
| verified | #2c6b4d | stamp moments only |
| muted | #6f6759 | secondary text |

## Typography
Two faces, two jobs. **Fraunces** (display serif, italic) = the human voice: hook headline, ledger
labels, privacy reassurance, end-card wordmark, stamp lettering; margin notes in Fraunces italic
pen-brown (the “teacher's note” voice). **Instrument Sans** = the machine voice: SMS text, extracted
values, API pill, captions, disclaimer. Headlines 84–108px, values 48–56px, captions 46px on
surface pills in the bottom safe zone (≥150px from the edge), disclaimer 42px — everything ≥40px so
it survives feed compression and small phones. The ৳ glyph renders via system Bengali fallback at
value size (verified in frames).

## Signature effects & transitions
1. **Lineage Morph** — pen-brown underline (nib tracking the stroke tip) highlights `Tk 1,250.00`
   and `FAKE12345A` inside the SMS; those values lift on slight arcs and settle onto ruled ledger
   rows while the rest of the sentence ghosts behind as lineage. Sender/Reference follow. Nothing
   appears from nowhere; the mechanism is taught silently.
2. **VERIFIED stamp slam** (~14.9s) — rough double-rule stamp, −8°, scales 2.0×→1.0× in 180ms hard
   ease-in, 4px paper shake (single, capped), ink-bleed ring pulse, one muted thud. Green at full
   opacity only at impact; a pen underline follows and the page dims 15%.
3. Everything else: stroke-drawn logo (real site P+check mark, pathLength=1), taped SMS card with
   overshoot settle, hand-underlined “Example” chips, crossed-out OTP·PIN in margin red, page-turn
   wipe into the end card, final 1.2s fully static hold for pause/screenshot/loop. No hard cuts
   inside beats, no strobe, no zoom whips.

## Storyboard (PV — locked script)
| t | Beat | On screen |
|---|---|---|
| 0.0–3.5 | Cold open | “Looks paid. Is it *real* — before you ship?”; ruled page writes itself; phone outline + taped SMS card (full example SMS, large) drops in; “Example” chip |
| 3.5–8.0 | Highlight sweep | Pen underlines amount, then TrxID; spans lift with pale wash; sentence dims to context. Caption: “A customer says they paid.” |
| 8.0–12.5 | Lineage Morph | Values arc onto ledger rows: Amount ৳1,250.00 · TrxID FAKE12345A · Sender 01700000000 · Reference order-8; ghost sentence behind; margin note “stays on your phone.” |
| 12.5–16.0 | Store check + stamp | Rows condense to “✓ verified” pill; caption “The store asks: is this payment real?”; **VERIFIED stamp slams**; muted chips: not_found · amount_mismatch · already_used; “SwipPay never holds your money.” |
| 16.0–18.5 | Privacy (calmest beat) | Phone-with-check glyph; OTP·PIN struck through; “Reads only bKash / Nagad payment SMS. OTP / PIN dropped on-device — never uploaded.” + never-holds-money line |
| 18.5–21.0 | End card | P+check logo draws itself; “SwipPay”; tiny VERIFIED stamp; “Know the payment is real, before you ship.”; “Early preview · Example data · Not affiliated with bKash or Nagad” |

## Audio (synthesized, sound-off-first)
All meaning is burned in; audio is a gentle second layer, no voiceover. Felt-piano-style arpeggio
(C-major pentatonic, ~70 BPM, sparse) over warm pad chords; pencil scratches synced to each brown
stroke, paper whooshes on morphs/page-turn, tape-peel when the SMS pins in, soft phone blip when the
message is read on-device, one deep-but-not-loud stamp thud at impact (music ducked −6dB under it).
Mono-compatible, no sub-bass, ~−25 dBFS mean / −7 dBFS peak in the WAV (mux adds a small lift).
Head/tail fades for clean looping.

## Accessibility & honesty guardrails
- Burned-in captions ≥2s dwell; meaning never carried by colour alone (word + ✓ + position).
- Ink-on-paper contrast is WCAG AA; no flashing/rapid cuts; single capped 4px shake.
- “Example” label stays in-frame wherever example data appears — never only on the end card.
- No bKash/Nagad logos, colours, or trade dress; names nominative only; end card carries the
  verbatim non-affiliation line. The stamp must never read as official bKash/Nagad verification.
- “Never holds your money” repeated; no wallet/cash/gateway visuals.
- Privacy wording (“OTP/PIN dropped on-device, never uploaded”, “reads only allowlisted payment
  SMS”) must match the shipped Android behaviour before publishing — verify against the app +
  Play policy wording; do not imply zero SMS permission.
- Green scarcity: stamp + tiny end-card stamp only. Other API answers stay muted brown/grey,
  labelled in words — never red/green traffic lights.

## Source & re-render
- Animation: `reel.html` (deterministic `window.__setTime(t)` timeline) + brand fonts in `fonts/`.
- Frames: `node render.mjs 0 21 30 frames/all 90` (headless Chromium via CDP, ~1s/frame).
- Audio: `python3 make_audio.py` → `audio/soundtrack.wav` (stdlib synth; keep the whoosh-envelope
  negative-base guard — `(-eps) ** 1.5` yields complex in Python).
- Mux: ffmpeg image2 30fps + AAC (see `render.log` / shell history). Poster frame:
  `frames/s4/f_00000.jpg` (stamp moment) works as a thumbnail.
- Suggested next assets: 16:9 safe variant (same timeline, recentered stage), reduced-motion cut
  (stamp fades instead of slamming), SRT sidecar from the script lines above.
