# Themes & custom templates

Output is themable. A theme chooses its palette and typography; a layout chooses which side holds the slides. Neither changes the underlying Markdown, timestamps or speech/image association.

## Choose a built-in theme

```sh
skiptodeck themes
skiptodeck html notes.md --theme github
skiptodeck render output/VIDEO_ID --theme monokai
skiptodeck run 'YOUTUBE_URL' --theme solarized-dark --layout slides-right
```

| Theme name | Appearance |
| --- | --- |
| `reader` | Warm paper, editorial serif headings; the default |
| `studio` | Dark charcoal with soft mint accents |
| `paper` | Compact serif type and restrained print styling |
| `solarized-light` | Solarized inspired warm light background |
| `solarized-dark` | Solarized inspired deep teal background |
| `monokai` | Classic charcoal, cream and bright green |
| `ubuntu` | Ubuntu inspired aubergine and orange |
| `github` | Familiar clean white, ink text and blue accents |

These are SkipToDeck adaptations inspired by familiar palettes, not official product integrations or endorsements. Reference palettes: [Solarized by Ethan Schoonover](https://ethanschoonover.com/solarized/), [Monokai colors in VS Code](https://github.com/microsoft/vscode/blob/main/extensions/theme-monokai/themes/monokai-color-theme.json), [Ubuntu's colour palette](https://design.ubuntu.com/brand/colour-palette), and [GitHub Primer theme reference](https://primer.style/product/getting-started/react/theme-reference/). Accent shades may be adjusted for reading contrast. Fonts use local fallbacks; nothing is fetched from a font CDN.

## Put slides on either side

```sh
skiptodeck html notes.md --theme github --layout slides-left
skiptodeck html notes.md --theme github --layout slides-right
```

`slides-left` is the default. `slides-right` puts the text first and the image second in both the visual and document order. On narrow screens the two columns stack in that selected order. Every built-in supports both layouts, including print. `run`, `render`, `rewrite` and `html` accept the same theme/layout controls.

`--template` remains an alias for `--theme`, so existing commands continue to work. Use one spelling per invocation; when repeated, the last theme/template flag wins.

## Create your own theme

Export all the complete, self-contained template starters:

```sh
skiptodeck themes --export my-themes
cp my-themes/github.html my-themes/workshop.html
skiptodeck html notes.md --template my-themes/workshop.html --output workshop.html
```

Open `workshop.html` in a text editor. It is a Go `html/template` document with ordinary HTML and embedded CSS. Start by changing the variables in `:root`:

```css
:root {
  color-scheme: light;
  --bg: #ffffff;
  --ink: #253443;
  --muted: #566575;
  --accent: #006d77;
  --line: #d3dde2;
  --code: #eff5f5;
  --sans: "Trebuchet MS", sans-serif;
  --serif: Georgia, serif;
}
```

Keep text contrast readable. You can change spacing, type, borders or print rules without touching data expressions. Keep CSS inside the template if you want a portable HTML result. To use a logo or another custom asset, embed it directly or provide a deliberately managed external URL.

Re-run the same conversion to preview each change. The input Markdown is never rewritten by the converter. Output must be a different file from its Markdown input.

## Understand template data

| Field | Type/purpose |
| --- | --- |
| `.Title` | Document title, escaped automatically |
| `.Layout` | `slides-left` or `slides-right` |
| `.Intro` | Safely rendered introductory Markdown HTML |
| `.Sections` | Ordered slide/speech sections |
| Section `.ID`, `.Title` | Stable row anchor and section heading |
| Section `.Time`, `.TimeURL` | First timestamp and optional source link |
| Section `.Images` | Image list; each has `.URL` and `.Alt` |
| Section `.HTML` | Safely rendered corresponding Markdown prose |

The exported starters define `visual` and `copy` partials. The section loop checks `$.Layout` and renders those partials in the selected order. Keep that conditional if your custom template should support `--layout`. You can design a different structure deliberately, using the same fields.

A minimal custom template:

```html
<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>{{.Title}}</title></head>
<body>
  <h1>{{.Title}}</h1>
  {{.Intro}}
  {{range .Sections}}
  <section id="{{.ID}}">
    <h2>{{.Title}}</h2>
    {{range .Images}}<img src="{{.URL}}" alt="{{.Alt}}">{{end}}
    <p>{{if .TimeURL}}<a href="{{.TimeURL}}">{{.Time}}</a>{{else}}{{.Time}}{{end}}</p>
    {{.HTML}}
  </section>
  {{end}}
</body>
</html>
```

Custom templates are trusted presentation code and can contain scripts or remote resources; use a template you trust. Raw HTML in input Markdown is disabled. Normal Go template escaping protects plain values; retain the supplied HTML/image fields rather than building unsafe strings.

## Prepare timestamped Markdown

Use one H1, an optional introduction, and one H2 section per occurrence:

```markdown
# A presentation

> AI summary. Check the original transcript for exact wording.

## Slide 001 — A useful idea

![Slide 001](../slides/slide-001.jpg)

*[00:20](https://youtu.be/8heRXDyKc78?si=YW6ykGXXZE2cM8on&t=20)*

The corresponding speech or source-grounded summary goes here.
```

H3 subsections stay in their parent row unless the heading contains a timestamp. Image-led Markdown without H2 headings also works. Preserve chronological occurrences, even when an image repeats. A speech-only section is supported when no slide applies.

Local raster images embed by default, up to 32 MiB each. Remote HTTP(S) images stay remote and are never downloaded implicitly. `--embed-images=false` rebases local paths relative to the HTML output; keep those files beside the shared result. Markdown keeps its own relative image references, so share the bundle when sending Markdown.

## Ask your agent

Copy the following plain-text instructions into your assistant. Replace the bracketed style or colors with your preference. This uses the same editable template contract as a theme you create by hand.

```text
Create a custom HTML theme for SkipToDeck using the template instructions at
https://rhwy.github.io/skiptodeck/docs/themes.html.

Start from an exported template (`skiptodeck themes --export my-themes`).
Use the style of [KNOWN THEME], or this palette: [BACKGROUND, TEXT, ACCENT COLORS].
Keep the slide/timestamp/text correspondence, embedded local images, mobile and
print styles, and both `.Layout` values: slides-left and slides-right.

Render an existing timestamped Markdown file with the new template and check
both column orders. Return the editable template, the Markdown source and a
rendered HTML preview. Explain how I can use the template with `--template PATH`.
Do not change extraction or transcript contents just to change presentation.
```

## Native PDF presentation

`skiptodeck pdf notes.md --theme github --layout slides-right` writes a native PDF and companion HTML while preserving the Markdown. `run --pdf` does the same for a video. PDF uses the palette and column order, local slide images, an embedded Unicode TrueType font and paginated text. It does not print arbitrary custom HTML/CSS through a browser. Remote images must be saved locally first. For additional Unicode scripts, provide an appropriate `--pdf-font PATH.ttf`; missing glyphs are reported rather than silently omitted.
