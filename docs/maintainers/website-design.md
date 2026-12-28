---
name: envctl website
description: The page is the boundary. Paper is the agent's side, ink is yours.
colors:
  ink: "#2d2c2f"
  deep: "#1c1b1e"
  quiet: "#5f5d66"
  edge: "#c5cbd6"
  wash: "#e9effa"
  paper: "#fdfdfc"
  name: "#afd7ff"
  mark: "#bcd8ff"
  on-ink: "#d9dbe2"
  pen: "#b3364a"
  pen-on-ink: "#ffb3a8"
  night: "#16191d"
  night-bar: "#23282e"
  night-line: "#3a4149"
  night-text: "#ece8de"
  night-dim: "#a5a69f"
  ember: "#ffd7af"
  leaf: "#d7ffaf"
typography:
  headline: { fontFamily: "Archivo", fontWeight: 620, lineHeight: 0.94, letterSpacing: "-0.04em", fontSize: "clamp(2.2rem, 5.5vw, 5.9rem)" }
  headline-opening: { fontFamily: "Archivo", fontWeight: 620, lineHeight: 0.94, letterSpacing: "-0.04em", fontSize: "clamp(2rem, 4.1vw, 5rem)" }
  headline-new-mac: { fontFamily: "Archivo", fontWeight: 620, lineHeight: 0.94, letterSpacing: "-0.04em", fontSize: "clamp(2.3rem, 6vw, 7rem)" }
  body: { fontFamily: "STIX Two Text", fontWeight: 400, lineHeight: 1.42, fontSize: "1.16rem" }
  label: { fontFamily: "Archivo", fontWeight: 600, fontSize: "about 1rem" }
  mono: { fontFamily: "JetBrains Mono", fontWeight: 450, lineHeight: 1.4 }
  hand: { fontFamily: "Nanum Pen Script", lineHeight: 1.05, fontSize: "1.25rem to 2.2rem" }
---

# Website design

Read this before you change `site/`, the README’s images, or add a public page with a look of its own.

## The job

The page makes a visitor understand envctl and want it: what it is, why, how it feels to use, what it cannot do, and how to get it. It is light on technical detail
and links to the [README](../../README.md) and [the guides](../README.md) for the rest. Each section answers one question:

| Section | The visitor's question |
|---|---|
| Opening: Add, Run, Use again, See all | What is it, and what does it look like when I use it? |
| Your keys are all over the place. Put them in one | Why would I want it? |
| Bring in the keys you already have | What about the keys I have now? |
| Your agent gets the name. The program gets the key | How can my agent use a key without seeing it? |
| Choose who gets the key | Which programs get each key? |
| Key changed? Tell your agent. Or do it yourself | What is it like to look after my keys? |
| Got a new Mac? Bring your keys | Do my keys come with me? |
| What envctl can't do | Where does it stop? |
| Install envctl | How do I start? |

## The idea

The page tells one story, from the first key to a new Mac: one place for the keys that are yours, which your agent helps you use.

The page is also the boundary. **Left is your agent and light. Right is your Mac and dark.** A name crosses the centre line and
becomes the covered key; what comes back is a name again. The key never shows on the left, moving or at rest. When something
new needs a place, first ask whose side it is on. A script stands on the right, because it gets the key, and what it prints
appears on the left as the agent sees it. The two Macs of backup and restore are neither side, so that section is light on both halves with a
dashed line between them.

The page says “your agent” and names no product, because envctl works with any agent that can run commands.

## Colour

Everything is printed in Sumi ink on near-white paper. A section has coloured halves only where it has two sides. A section about one
thing is plain paper, and the two kinds alternate, so that no two blocks of colour run into each other. The limits stand on Wash, and the page
ends on ink. Each other colour has one job.

| Colour | Job |
|---|---|
| Ink `#2d2c2f` | The user’s side, headings, solid buttons. Text is the slightly darker `#1c1b1e` |
| Paper `#fdfdfc`, Wash `#e9effa` | Plain sections are Paper. The agent’s side is Paper in the opening and Wash below it. Wash also holds text to copy |
| Name blue `#afd7ff`, Mark `#bcd8ff` | A key’s name, on its tag. As a highlighter, the words to catch when skimming |
| White label with dots | A covered key, as you see it when you type one. A value is always dots, never sample text |
| Pen `#b3364a`, on ink `#ffb3a8` | Handwriting, and nothing else |
| Ember `#ffd7af`, Leaf `#d7ffaf` | Inside terminal windows only, as envctl prints them |

Text needs at least 4.5:1 against its ground. Quiet `#5f5d66` is the lightest grey that may carry text on paper.

## Type

- **Archivo**, large and tight, for headings, menus, tabs and buttons.
- **STIX Two Text** for sentences.
- **JetBrains Mono** for characters a person types or a machine prints, and for nothing else.
- **Nanum Pen Script** for handwritten notes of a few words, in lower case, and for the signature in the footer.

The fonts are served from `site/fonts/`, each beside its licence.

## Layout

- Two halves meet at the centre line. Use them where both sides act or are compared: the opening, before and after, one run, and a changed key.
- Other sections run full width, with the heading in columns 1 to 8 and the introduction in 9 to 12.
- At 900px and below, the halves stack, with the agent first and your Mac beneath, and the name crosses downwards.
- Corners are square. Only things that lie on the page cast a shadow: windows, tags, a backup file.
- A window keeps one size from its first frame to its last, so nothing below it moves.

## Parts

- **Name tag.** Blue, pointed on the left, with a hole. It holds an environment variable’s name, or a name and `set`.
- **Window.** Night background with a title bar that says what it is. The user’s window has a lighter border and bar, to stand out from ink.
- **Seam.** The centre line lights up in name blue, at the height of whatever is crossing it.
- **Covered key.** A white label with dots: `.cover` on the page, `.dots` in a window’s own letters.
- **Slot.** A dashed outline where a window will open.
- **Copy block.** The text to copy on Wash, joined to a solid **Copy** button that answers **Copied**.
- **Tabs and steps.** Words with a 3px line beneath. On a tab it marks the selected one. On a step of the opening it fills as the step plays.
- **Handwriting.** Explains the one thing beside it, and signs the footer.

## Motion

There is one movement: something crosses the centre line because that is what happens in envctl. A name goes to your
window, “set” comes back, a script gets the key, an encrypted file goes to a new Mac.

- A scene is a function of time in `site/page.js`. Elements say when they appear with `data-at` and `data-until`, and what travels says where and when with `data-fly` and `data-span`, in seconds.
- What travels leaves from one resting copy and settles exactly on the next, which takes over at that moment. A backup file fades out in the window that reads it. Something moves within the first second.
- A tag that becomes a key crosses as two copies, the name and the dots. Each side of the page shows only its own copy, cut at the centre line. On a phone `page.js` measures where that line is.
- Scenes start when they are in view, wait while off screen, play once and end on the finished state. Each has pause and replay.
- With reduced motion, or without JavaScript, the page shows the finished state, with the opening’s windows one below the other. Write the markup as that finished state.

## Words and proof

- Plain words and short sentences. Say what envctl doesn’t protect as clearly as what it does, within what [the security guide](../security.md) supports.
- Text inside a `data-envctl` window is what envctl prints. The acceptance tests run envctl with made-up keys, compare every line, and check every command and flag the page shows.
- A heading makes sense without the text beneath it, and a step says who takes it: your agent or you.
- Each heading in *What envctl can’t do* states the limit itself.
- The story is the voice memos that an agent transcribes with `OPENAI_API_KEY`, as on the README and in the guides. Beside it stand other keys that belong to a person: `BRAVE_API_KEY`, `ELEVENLABS_API_KEY` and `GITHUB_TOKEN`.
- Text to copy works for every visitor, so it holds no example name or folder.
- One place for your keys is not one key for every project. `scan` stands second, after `migrate`, and the page suggests that each project gets a key of its own.
- The agent’s chat and the memos are made up, and a line beneath the demonstration and the footer say so. No invented users, quotes or numbers.
- The page loads nothing from anywhere else: no trackers, outside fonts or outside scripts.

## Logo and images

The logo is the name tag with *envctl* on it, drawn as outlines: `site/logo.svg` on light grounds, `site/logo-dark.svg`
on ink. `site/favicon.svg` is the tag alone, for small sizes. Leave clear space of half its height around it.

`scripts/draw-images` draws the README banner and clips, the social image and the icons from the website’s own files.
Run it after a change to the opening demonstration, the colours or the logo, and look at the results.

## Work on it

The folder is the website, and there is nothing to build. To see it, run `python3 -m http.server -d site 4180` and open
`http://127.0.0.1:4180`. After a change, run `scripts/check-site`, which plays every scene, makes sure
that a key stays on its side and uses every control at six widths, then look at the page yourself, with reduced motion too. Then run `go test -run TestPublicSite ./internal/cli` and `go test -tags=acceptance -run TestAcceptanceSite ./internal/cli`.
