# go-slides.github.io

Hugo source for **<https://go-slides.github.io/>**, the landing page of the
[`go-slides`](https://github.com/go-slides) organisation.

```sh
hugo server          # preview
hugo --minify        # build into public/ (gitignored)
```

## Languages

The page is in English (the root) and in `/de/`, `/es/`, `/fr/`, `/it/`, `/pl/`,
`/pt/` (Brazilian Portuguese, `pt-BR`), `/ru/`, `/uk/`, `/ja/`, `/ko/` and `/zh/`
(Simplified Chinese, `zh-Hans`); a selector in the top bar lists each by its own
name, in this order: English, then by script (Latin, Cyrillic, CJK), alphabetically
by language code within a script. The docs links follow the language
(`/docs/latest/<lang>/`). The machinery is the landing kit's (v0.8.0; the
Italian, Polish, Portuguese, Russian and Ukrainian words need v0.11.0).

- The words of the page are `i18n/<lang>.yaml`, with the keys of `i18n/en.yaml`
  (a missing key shows in English).
- The cards (`params.outputs`, `params.repos`, the hero) stay English in
  `hugo.toml`; each language translates them in
  `config/_default/params.<lang>.toml` (`[tr.out.<id>]`, `[tr.repo.<name>]`,
  `[tr.hero]`), by id or name, the hero cards in the same order.
- `go run ./tools/i18ncheck` (run by CI, from `tools/i18ncheck`) fails when a
  language lacks a key or a card, or changes a tag, a link, a `<code>` or a
  placeholder.
- The playground's own UI (the editor drawn in WebAssembly) speaks the page's
  language: see "The playground's languages" below.
- The translations are machine-made; a native review is welcome.

When the release version changes (`params.version`), the English words in
`i18n/en.yaml` change with it, then the translations.

## The playground's languages

The playground's own interface (ribbon, tooltips, status lines, dialogs, file
panel, help, errors) is in twelve languages, those of the site (en, fr, de, es,
it, pt-BR, pl, uk, ru, zh-Hans, ko, ja), and follows the page's: `/fr/playground/`
is French. The words are `playground/i18n_<lang>.go`, typed keys
(`i18n_keys.go`) over English (`i18n_en.go`); counted messages carry the CLDR
plural forms of the language (one/few/many/other). `go test` fails on a key
missing in a language, a changed placeholder, a missing plural form, or a
literal text in a view. A language is chosen by the URL; the selector's choice
is kept in `localStorage` and applies to the English page only.

Cyrillic, Chinese, Japanese and Korean are not in the bundled face: `go run
./cmd/build` cuts Noto Sans to each language's repertoire
(`playground/fontsubset`) into `static/playground/fonts/ui/` (60 KiB, 0.7 to
2.3 MiB), and the page fetches only the one its language needs. Not translated:
the example decks, the help the editor package writes for a directive, the
compiler's diagnostics, and the file tree's own context-menu labels (the
toolkit's). `playground/browsertest/i18n.cjs` takes the pictures
(`node i18n.cjs http://127.0.0.1:PORT DIR fr de ja ...`), never inside a repository.

## The playground: `/playground/`

`playground/` is a nested Go module: the playground at
<https://go-slides.github.io/playground/>. One WebAssembly module runs twice:

- in the page, as a [go-widgets](https://github.com/go-widgets) canvas
  application (the same shell as go-fft's and go-tex's playgrounds): the
  editor with completion from go-slides' `editor` package, the help pane,
  the problems, and a command ribbon (go-widgets' `Ribbon`, `playground/ribbon.go`);
- in a Web Worker (`static/playground/worker.js`), as the renderer, so typing
  never waits for go-slides. The page compiles the module once and hands it
  to the worker; a render that takes over 5 s stops the worker and starts
  another.

The preview is an iframe kept over the canvas's preview pane. It is
sandboxed without `allow-same-origin` and its document carries a Content
Security Policy that runs only its own scripts (by nonce or hash); the
deck's raw HTML follows Marp's allowlist. A shared link carries the deck in
its fragment, deflated: nothing is sent to any server.

**Present** opens the presenter view in a second window. The page opens the
window itself (`about:blank`, same origin) and writes into it a shell holding
another iframe, sandboxed the same way, with go-slides' presenter view. The
two sandboxed pages have no storage to share, so they sync through their
parent (`viewer.SyncParent` in go-slides): each posts `{slidesSync}` to its
parent and the page relays it to the other. No iframe that runs the deck is
given `allow-same-origin`.

**Files** is the deck's project, left of the editor (a go-widgets
`toolkit.FileTree` over the draft project of the store): `deck.md`,
`slides.yaml`, `themes/`, `kinds/`, `media/` — the layout the `slides`
command and the VS Code extension read. A file opens in the editor with its
language (Markdown, YAML, HCL, JSON, CSS) and its diagnostics; rename,
new file or folder, delete (confirmed), drag to move, context menu, APG
treeview keys. New theme (built on default, gaia or uncover with `@import`),
new kind and new data file start from templates and are listed in
`slides.yaml`; the project's themes join the Theme list. The whole project
downloads as a `.zip` (unzipped, `slides build deck.md` builds it) and opens
from a `.zip` or a folder (File System Access API where there is one, an
`<input webkitdirectory>` elsewhere). An import refuses paths that leave the
project, more than 256 files, 8 MiB a file (64 MiB for a video), 64 MiB in all,
and archives that inflate more than 100 times (`playground/zip.go`, fuzzed).

A video (`.mp4`, `.m4v` or `.webm`, picked, dropped or pasted like an image) goes
into `media/` as bytes and is named in the deck as an image,
`![clip](media/clip.mp4#t=12.5)` (`loop`, `muted` and `autoplay` in the alt text
as go-slides reads them). It may hold up to 64 MiB, go-slides' own bound, and a
larger file is refused with a message in the status line; the project's 64 MiB
still holds for all its files together. Unlike the other media, its bytes go to
the renderer with every build that carries a new version of the file
(`Request.Videos`: the worker keeps the versions it was sent, so a keystroke
carries none), because go-slides decodes the poster frame from them (H.264
only; another codec gets a neutral card and a `video.codec` warning), and to the
export worker as `doc.Doc.Media` (`"media"` in the JSON), which the PowerPoint and
OpenDocument exports embed behind the poster; the PDF links to the file. The
preview's frame sets the `src` of every `video[data-slides-video]` to a `blob:`
URL of the project's file (`mediaScript`, `URL.createObjectURL`, revoked when
the file is replaced or removed): the bytes never leave the browser, and the
page's CSP allows it with `media-src ... blob:`, which it already had for the
other media. `browsertest/video.cjs` loads the frame under the page's policy and
checks the URL, its revocation and that nothing is refused or fetched. The
video support is go-slides v0.19.0's (go-slides/slides#93).

An asciinema recording (a `.cast` file, v2 or v3) added to the project goes into
`media/` too, but as text, not as a medium: go-slides reads it when it builds the
deck (`![demo](media/demo.cast#t=12.5)`), so it travels with the other text
files on every build and counts against their 2 MiB (`mediafiles.MaxText`).
The preview replays it in go-slides' own small player, which the frame loads as
one of its own scripts (by its nonce) and which fetches nothing; under
`prefers-reduced-motion` it starts paused. The exports draw the screen at
`#t=` as vector text. `browsertest/cast.cjs` loads the frame under the page's
policy and checks that it plays, seeks, starts paused when motion is reduced,
and that nothing is refused or fetched.

A theme package (`x.gsta.xz`, go-slides/slides `themepack`: one tar (ustar/pax)
compressed with xz, with a `theme.hcl`, the CSS, fonts, images and kinds of a
theme) is imported into the
open project from Project ▸ Add media…, or by dropping it on the panel or
the editor. It is checked by `themepack.Read` under the library's default
limits (a package is untrusted input: unsafe paths, links, decompression bombs, CSS that
imports or loads from outside, SVG with script, fonts that do not parse, sums
that do not match, a newer go-slides than this page), then written as the
files the project already has: `themes/<name>.css` (the theme as one Marp
sheet, every font and image inlined as a `data:` URL, which the page's CSP
already allows) and, when the package brings kinds, `kinds/<name>.yaml`, both
listed in `slides.yaml`, in one Undo step. Nothing is written when a package is
refused, when its name is a built-in theme or one the project defines already
(under another file or with other bytes), when its base theme is neither
built in nor in the project, or when the text would pass the 2 MiB the
renderer is sent (`MaxTextFiles`). The archive itself is not kept
(`playground/themeimport.go`).

Media dropped or pasted on the editor go into `media/` as bytes, and the
deck names them (`![](media/x.png)`): the deck stays small and readable. The
preview's frame has an opaque origin, where a `blob:` URL made by the page
does not load (measured), so the page posts the media's bytes into the
frame, whose own script makes `blob:` URLs of them in its own origin and
puts them in place of the paths (`playground/media.go`); the CSP is
unchanged but for `blob:` in `media-src` and `font-src`. Export ▸ HTML page puts
the media into the page as `data:` URIs. The PDF, PowerPoint and
OpenDocument exports render the same project: the export worker is posted
the project's text files and the same media `ArrayBuffer`s as the preview
frames, reads `slides.yaml`, themes, kinds and data files through the same
`vfs.FS`, and puts the media into the slides as `data:` URIs
(`playground/mediafiles`, shared by both modules, with the bounds).
Share link carries the deck only, and says so when the project holds more.

The write-ahead journal (`playground/journal.go`) holds the project's text
files with the deck (version 2 of its entry): a theme edited and the tab
closed at once keeps the edit; a file deleted since the last save stays
deleted. Media stay in IndexedDB alone.

While the module downloads, a carousel presents go-slides. Its cards are
listed in `data/playground_cards.json`, and their pictures are the slides
of `playground/cards/cards.md`, which `cmd/build` renders to JPEG with
go-slides itself (about 50 KiB in all; `--wasm=false` renders only them).
The carousel is the landing kit's `loading-carousel.html` (landingkit
v0.4.0). The loader calls `landingkitCarousel.downloaded()` and
`landingkitCarousel.done(reveal, onWait)`. It follows the WAI-ARIA carousel
pattern. It shows only while the module is
still downloading after 300 ms, so a cached module never flashes it. It does not
rotate under `prefers-reduced-motion`, and it stops on hover and on focus.
When the editor is ready, the carousel fades out, unless the reader is in
it: then a Start button waits for them. `browsertest/tour.cjs` covers all of
this on a throttled network.

The deck survives reloads. **`playground/store`** is the page's project
store: a project is files (path → bytes) with a little metadata, kept in
IndexedDB. The deck is `deck.md` in project `draft`, the draft it last
replaced is in `previous`, and the UI state is in `ui`. A save writes only
the changed files, in one transaction. go-slides reads a project through
`Project.FS` (a `vfs.FS`). The draft is saved 500 ms after the typing stops,
and on `pagehide` and `visibilitychange`. A shared link wins over the draft,
which stays restorable from the **Draft** menu. Tabs announce their saves on
a BroadcastChannel; a tab never erases another's draft, which becomes the
previous one. Reset and the examples keep the draft the same way.
`browsertest/draft.cjs` covers reloads, tabs, a shared link and Forget.

IndexedDB is asynchronous, and a closing page may not wait for the write. So
the deck's text is first written, synchronously, to a write-ahead journal
in `localStorage` (`playground.Journal`): on each save tick, and on
`pagehide` and when the page is hidden. At the next load, a journal newer
than the stored draft is replayed into it, stored, then cleared. Media stay
in IndexedDB. A deck over the journal's budget (1 Mi characters) falls back
to IndexedDB alone, and the status says so once.

**Undo and Redo** (`playground/history.go`; the Home tab, Ctrl/Cmd+Z,
Shift+Ctrl/Cmd+Z, Ctrl+Y) answer from two histories. The first is the
editor's, one per file: each file keeps its own `toolkit.TextHistory` while
another is shown, so Undo never puts one file's text into another. Then the
project's (`toolkit.UndoStack`): an example, Reset, a .zip or a folder opened,
a draft restored, a file or folder deleted or renamed, each one step that puts
every file, folder and the open file back. A project step clears the files'
histories and its Undo brings them back; Redo restores everything as it was
when Undo was pressed, so neither direction loses work. Undoing was chosen
over asking: the existing questions (a .zip, Reset) stay, but no new ones.
`browsertest/history.cjs` covers the keys, the buttons and a Reset undone.

**The theme editor** (`themedoc.go`, `themevm.go`, `scene_theme.go`; Home ▸ Look
▸ Theme editor) edits a theme of the project with controls while the preview
follows. The theme is kept as a package folder, `theme-src/<name>/` (what
`slides theme pack` reads: `theme.hcl`, the sheet, `fonts/`, `assets/`), and
`themes/<name>.css`, the sheet the preview and the exports read, is compiled
from it by `themepack` (the library the CLI verifies with), so what is shown is
what is exported. A package imported (Add media, a drop or the pane's Import)
keeps its files there, so it can be edited.
- *Palette*, *typography*, *logo* and *page number* are the controls of
  go-widgets' `Inspector`: a colour is picked (`ColorPicker`) or typed, a font
  chosen (`FontPicker`), a number given a unit, a placement chosen from a list.
  They write custom properties (`--gsta-background`, `--gsta-font-body`…) and
  the few rules that use them into one fenced block of the sheet. *Details* are
  `theme.hcl`'s fields (version, authors, licence, base theme…).
- A `ContrastBadge` per pair of text and ground shows its WCAG ratio live, with
  its level (AA, AAA) or "Fail" in words, never by colour alone; headings are
  large text.
- *Edit CSS* shows the sheet in the editor. The controls and the CSS stay in
  step through the fenced block: a value edited by hand inside it is read back.
  What is outside the fence is the person's, byte for byte. A rule added inside
  the fence is something the controls cannot show, so they stop writing, say so
  in the pane and in the status, and *Restore the block* rewrites it from the
  values it holds and nothing else. The controls never overwrite the person's CSS.
- *Import* opens a `.gsta.xz` (checked as the CLI checks it: the coded `theme.*`
  diagnostics go to Problems, in the page's language, and nothing is changed) or
  a loose `.css` (an `@import "gaia"` moves into `extends`, as a package names
  its base there). A font added keeps `LicenseRef-unspecified` until the
  licence is said under *Details*; an edit the library would refuse (a
  half-typed version) is not stored.
- *Export .gsta.xz* builds the package in the browser with `themepack` and reads
  it back under the same limits (`slides theme verify` agrees:
  `browsertest/themeeditor.cjs` runs the CLI on the download); *Export CSS*
  downloads the compiled sheet. Nothing leaves the page.
- The name field renames the theme on Enter (its folder, sheet, kinds file and
  the deck's `theme:` move, as one step); each added font has rows for its
  face's weight (a number or a range) and style, and its licence.
- Every edit is a step of the project's Undo, edits of one control in a row
  being one step, and keeps what it replaced as a version; *Save version* keeps
  the theme and its version as a named one.
`browsertest/themeeditor.cjs` drives import → edit → export → import in a second
browser (the same values, metadata and sheet, and the same bytes again).

**Versions** (`playground/versions`, `versionsvm.go`, `scene_versions.go`)
keep the whole project in IndexedDB, no server. A version is kept:
- automatically, at most every 2 minutes, on the draft's save tick;
- before each whole-project step, and at each export and share link;
- by name, with Save version….

Each distinct file content is one blob named by its SHA-256, so versions
share what did not change, and `v:index` lists the versions. Pruning keeps
the 20 newest automatic versions, then one an hour for a day and one a day
for a month. Named versions stay until deleted, 50 at most. All versions
together take at most 96 MiB. A full store drops automatic versions and
tries once more.

The writes are ordered so that a tab killed between any two leaves a store
the next load repairs: the index lists new blobs as pending before they are
written, and unused ones as trash before they are deleted. A test kills the
tab after every possible number of store calls and checks that nothing is
lost or left over.

The Versions pane (Home ▸ Versions) lists them:
- Preview renders a version in the preview;
- Compare with now shows a `toolkit.DiffView` (Myers line diff from
  `toolkit/textdiff`) file by file in the editor's place, inline or side by
  side, with F7 for the next change;
- Restore is one step of Undo.

The **GitHub pane** (`gitvm.go`, `gitframe.go`, `scene_git.go`,
`cmd/playground-wasm/gitframe.go`; Home ▸ GitHub) goes through the git frame
below, whose module uses [go-browserhttp/browsergit](https://github.com/go-browserhttp/browsergit)'s
REST adapter, straight to the forge's API with no proxy:
- Load reads a repository folder holding `deck.md` (one step of Undo, kept as a
  "From GitHub" version);
- Propose changes… creates a NEW branch `slides/<title>-<time>` and a pull
  request, never writing to an existing or default branch;
- Check for changes compares GitHub's newer version with yours; Take theirs
  loads it;
- the explorer marks what differs from what you loaded: `M` modified, `A` added,
  `D` deleted (the file stays listed, struck through), `!` where GitHub changed
  the same file differently since (a conflict Take theirs would overwrite), and a
  folder is `M` when anything under it is. The marks are
  `toolkit.FileTree.SetRepository` over a `vcs.Repository` (`gitrepo.go`) that
  reads the project against the base's file hashes, which are kept with the base.

The pane itself is `toolkit.ForgePane` (`scene_git.go`), the toolkit's widget for
the pane of an editor that works against a code forge, over `forgeModel`
(`forgemodel.go`): the view-model's observables and commands. go-tex's pane is the
same widget over its own model.

**The token is not in this page** (go-slides#90). In client mode the pane holds
no token and makes no forge call. A document on a second origin,
[go-slides-usercontent.github.io](https://github.com/go-slides-usercontent/go-slides-usercontent.github.io)
(github.io is on the Public Suffix List, so a site of its own with storage of
its own), is embedded over the pane in an iframe. The token (a fine-grained
PAT: Contents and Pull requests read/write) is typed into a password input of
**that** document; it makes the forge calls, keeps the token in its own
`localStorage` only when "Remember on this device" is ticked, does the GitLab
redirect sign-in (a popup of its own origin, PKCE) and answers typed
`postMessage` commands from this page: `load`, `propose`, `refresh`,
`disconnect`, `status`. The page's side is a `remote.Remote` that sends those
commands (`gitframe.go`), so Load, Propose changes… (a NEW branch `slides/…`
chosen by the frame, never forced) and Check for changes work as before. There
is no command that takes or returns a token: a script injected into the page
finds none, in memory, in storage or in a message, and cannot read the frame
(another origin). **What it can still do**: read the frame's nonce (the iframe's
`src`) and send the typed commands, as it always could (read the loaded folder;
ask for a proposal, which the frame now shows and the person must confirm there
with a click on the frame's own button), and draw a fake pane over the frame and
ask for a token itself (a phishing of the person, which no page can prevent
inside its own window). The page says hello to the frame (origin, source, nonce)
because Firefox has no `location.ancestorOrigins`.
A token an earlier version kept in this origin's `localStorage` is removed at
first load, unused, and the pane says so; Forget my drafts disconnects the frame.

The page's CSP is `default-src 'self'` with `connect-src 'self'` (no forge),
`frame-src 'self' blob:` and the frame's origin, no object, form or `<base>`,
workers from the page only, scripts from the page (and `wasm-unsafe-eval`, never
`unsafe-eval`): a script injected into the page cannot send anything out by
fetch, XHR, a beacon, a form, a frame, an object, a worker or a script from
another host. It can still send what the page holds as the URL of an image, a
style sheet or a media file: the preview frames are `srcdoc` iframes, which
inherit the page's policy, so `img-src`, `media-src`, `style-src` and `font-src`
must allow the https images, style sheets and media a deck links. What it holds
no longer includes a forge token. Also open whatever the policy says: top-level
navigation and `window.open` (the `navigate-to` directive shipped in no browser)
and DNS prefetch (Chromium does not apply CSP to it; the page's
`x-dns-prefetch-control: off` narrows it in Chromium only, it does not close
it). `browsertest/csp.cjs` asserts all three open. `gitvm_test.go`
(`TestPlaygroundPageCSP`), `gitframe_test.go`, `browsertest/csp.cjs` and
`browsertest/git.cjs` probe the policy and search the page's memory, stores and
messages for the token, in Chrome, with the frame served from a second loopback
origin. `.second-origin.json` declares the frame's origin and the `second origin
verified` CI job (`secondorigin verify`) fails when the published frame drifts
from it (its CSP, the origins it accepts) or the origin disappears. The frame's
own tests (PKCE sign-in, GitLab, schema, nonce) are in its repository.

**GitLab.com**: the frame's forge list offers GitLab, with a personal access
token (scope `api`) or **Sign in with GitLab** (authorization code flow with
PKCE for a public client; `browsergit/oauth`, RFC 7636 / RFC 9700), in the
frame. Sign-in is on once its Pages workflow names a GitLab application (not a
secret): register one at gitlab.com ▸ Preferences ▸ Applications, **not
confidential**, scope `api`, with the redirect URI
`https://go-slides-usercontent.github.io/callback.html` (one for all languages).

**Server mode** (`gitdvm.go`, `scene_gitd.go`): served behind a self-hosted
[slides-gitd](https://github.com/go-slides/gitd) on its own origin, the page
asks `GET /api/git/session` there (`browsergit/gitd`): a 401 shows **Sign in**,
a session shows who is signed in and the repositories the server grants, and
anything else (a static host's 404) leaves the pane exactly as above. In this
mode the token, Remember and OAuth controls are gone, a token an earlier visit
remembered is forgotten, and Load, Propose (the server names the branch,
`slides/<readable>-<hash>/…`), Check for changes and Take theirs go to
`/api/git/*` on the same origin, with the session cookie (HttpOnly, Secure,
SameSite=Strict: no script reads it) and a CSRF token kept in memory only. No
forge host is contacted. When the sign-in ends the pane says so and offers Sign
in; it never falls back to a token. A repository remembered from another
person's visit that the server does not grant is dropped. `selfhost/Caddyfile.gitd`
serves it with `connect-src 'self'`. `browsertest/gitd.cjs` drives two people in
two browser contexts against the real slides-gitd code (`cmd/gitdfront`, with
oauth2-proxy faked by its trusted-header mode) and checks that neither sees the
other's repositories, decks, branches, session or tokens, even when handed the
other's cookie, CSRF token or identity header.

**Your own token on the server** (`gitdvm.go`, `scene_cred.go`; needs slides-gitd
with the credential page, go-slides/gitd#18). A forge the administrator configures
with `auth: "user-token"` (GitLab, say) answers 428 `no-credential` until each
person has stored a token of their own. The pane then says so and shows **Store
on the server**, **I stored it, retry** and **Forget my token on the server**.
The page has no field for the token and never holds it: the page's policy lets a
script send what it reads out by an image URL, and in server mode the page holds
no forge token. **Store on the server** opens `/api/git/credential/page?forge=…`
in a new tab with `window.open(url, "_blank", "noopener,noreferrer")`: a page of
slides-gitd itself, with `Cross-Origin-Opener-Policy: same-origin`, a policy with
no script, a form token of its own and no way to be framed or fetched, where the
token is typed and posted. **I stored it, retry** runs the refused call again
(Load, Propose or Check for changes). **Forget** asks the server to forget it
(`gitd.Client.ForgetCredential`, which carries no token). The front must not add
its own policy to that route: `selfhost/Caddyfile.gitd` gives its headers to the
static site only, and `selfhost/caddytest` runs the real Caddy to check the page's
headers arrive unchanged. `browsertest/gitd.cjs` checks, with a person whose token
is not stored, that a script which opens that page without `noopener` gets no
reference to it and cannot fetch it, that the token is posted once from that
tab, and that after a store, a retry and a forget the playground page's memory,
storage, messages and requests hold none.
That isolation rests on the playground page **not** sending
`Cross-Origin-Opener-Policy: same-origin` (it sends none today): with the same
policy on both, the two pages would share a browsing context group and an opener
could read the form. Cross-origin isolation for the playground (wasm threads,
say) would therefore have to move the credential page to another origin first;
`gitd.cjs`'s no-`noopener` check is what turns red if it does not.
One risk no header covers: a script in the playground page could draw a token box
of its own. Type a token only into the separate tab whose address is
`/api/git/credential/page`, never into the playground.

The **ribbon** has four tabs, all views on the view-model: **Home** (Undo,
Redo, the example, Reset, the theme, Present, Share link, the Draft menu), **Insert**
(New slide, Image, Background with its left and right split, Math, a Go code
block with line numbers, a Kind picker), **View** (the preview mode, Present,
the Minimap and Slides toggles) and **Export**. A button is an `Action` over an
`mvvm.Command`; a drop-down or a toggle shares the observable the view-model
already has. It scales down by group priority as the window narrows, collapses
to its tabs (Ctrl+F1 or the chevron), shows keytips on Alt, and its tooltips
give a description. The Insert tab's commands (`playground/insert.go`,
`insertvm.go`) are text edits at the caret, or around the selection, made
through the editor so Undo takes them back, and always in the deck (a project
file open in the editor is left alone). Image and Background open the browser's
file picker and store the file in the project's `media/` like a file dropped on
the panel (`cmd/playground-wasm/pickimage.go`), the deck then referring to
`media/x.png`. The browser tests click the tabs and controls by the names
`goSlidesDebug().rects` gives them (`tab-View`, `mode`, `save-pdf`, ...).

The panes beside the editor (the file panel, the thumbnails, the help) each
have a width of their own and a toggle on the View tab, and the ribbon
collapses (Ctrl+F1): the editor gets the larger share of what is left, about
60 columns even at 1280 px. A window starts with the file panel off below
1440 CSS px and the help off below 1700; once the person switches a pane or the
ribbon, the choice is kept with the rest of the UI state (`ui` project) and wins
over the width (`playground/panels.go`).

The panes are resizable: a `toolkit.Splitter` (go-widgets/toolkit v0.339.0, after
the WAI-ARIA window-splitter pattern) puts a divider between the file panel, the
editor, the thumbnails, the preview and the help. Drag one (the preview's iframe
is shielded from the pointer while you do, so the drag never stops at its edge),
double-click or press Enter on it to pull a pane shut and bring it back, or use
F6 to move between the dividers and the arrows, Home and End to move one. The
defaults are 190, 168 and 280 px for the three columns and 6:5 for the editor and
the preview; what the person changed is stored in the `ui` project (`w-files`,
`w-thumbs`, `w-help`, `w-split`) and the defaults never are. The frames over the
canvas follow a drag live. `browsertest/split.cjs` drives all of it at 1920x1080
and 1280x800, light and dark, and `rail.cjs` drags the thumbnail divider.

Each pane can be closed: a `toolkit.ClosablePane` header (title and a close button,
named and tipped in the 12 languages) wraps the file panel, the editor, the
thumbnails, the preview, the help and the Versions, GitHub and Theme panes
(`playground/scene.go`, `scene_panes.go`). The others share the room it leaves
and it comes back at its width. The View tab has a toggle for each pane (no
keyboard shortcut: every combination of Ctrl, Alt and Shift with a digit or
letter is a browser, OS or AltGr shortcut somewhere; the ribbon's keytips,
Alt then V, reach the toggles). The editor and the
preview are `Essential` for the splitter: the last of the two refuses to close
(button disabled with a tooltip saying why, the toggle refused). Which panes are open is stored in the `ui` project
(`files`, `editor`, `thumbs`, `preview`, `help`) with the widths; Versions,
GitHub and Theme, opened for a task, start closed. The close buttons are stops
of the F6 ring (F6, Tab / Shift+Tab, Enter or Space; the keyboard goes back to
the editor and a closed pane keeps none). `browsertest/panes.cjs` closes and
reopens all eight at 1920x1080, light and dark, tries to close the last one two
ways and reloads.

The **Format** tab (`playground/format_*.go`, `formatvm.go`, `ribbon_format.go`)
edits the Markdown through the same pure `Change`s as the Insert tab, so one press
is one step of Undo. What Marp can say decides what it writes: `**bold**`,
`_italic_`, `~~strike~~` and `` `code` `` toggle on the selection or the word at the
caret (Ctrl/Cmd+B, I, E, Shift+X) and their buttons show the state at the caret;
underline has no Markdown, so Ctrl/Cmd+U wraps in `<u>…</u>`, which marp-core's
default HTML allow-list (go-slides `deck/sanitize.go`) keeps, with raw HTML off;
headings, lists and quote toggle on the selected lines; the rule is `<hr>`, because
`---`, `***` and `___` all separate slides (a test renders each); the table is
inserted from a grid (go-widgets/toolkit `RibbonGrid`, v0.340.0), and rows, columns
and the `:---:` column alignment are edited at the caret, the table rewritten
aligned after each edit; slide text alignment is a `<style scoped>` block in the
slide, taken over by Marpit before the HTML filter, so it works with raw HTML off
(a `style` attribute would not pass the list). Ctrl/Cmd+K makes a link with its url
selected. `format_render_test.go` renders what each command writes;
`browsertest/format.cjs` drives the tab at 1920x1080 and 1280x800, light and dark.

**Design mode** (View tab, `CanvasVM`) lets you select an image in the preview and
resize it with eight handles. The Markdown stays the only state: during the drag
the frame's overlay script moves a ghost and makes no wasm call; on release the
page calls go-slides' `editor.Plan` with the render's digest and applies the text
edits as one undo step. A refusal (`stale`, `unsafe`, `unsupported`) is shown in
the page's language; images a template made are shown locked. The preview's
Content Security Policy is unchanged (the overlay is a third nonced script).
`browsertest/canvas.cjs` drives a resize and checks the text, the preview and Undo.

**Export** offers the HTML page, PDF, PowerPoint and OpenDocument. It runs
the command's own path in two halves:

- `playground/exportdoc` runs `slides.Render` with the box frame and the
  project's configuration, giving go-slides' `doc.Doc`. It runs in a worker
  of the page's own module, which already has the renderer.
- `playground/exporter` takes that Doc as JSON and runs `export.EachLayout`
  into the vector PDF (with its outline), the editable PPTX or the editable
  ODP. It runs in a second module, `export.wasm` (`cmd/playground-export`).

The editor downloads `export.wasm` only on the first export, with progress,
while the deck is being rendered. It compiles the module as it arrives
(`WebAssembly.compileStreaming`) and runs it in a worker of its own. The URL
carries the deploy's sha, so the browser keeps the module cached.

The module carries only what an export uses (`cmd/build`'s `ExportTags`):

- **No renderer.** It takes the rendered Doc, so it has no goldmark, rouge,
  hcl/cty, yaml, templates, tex math or themes (go-slides v0.14.0's `export`
  imports none of them).
- **No JavaScript engine** (go-webengine's `webengine_nojs`). go-slides fits
  headings in Go, so no export runs a script.
- **No HTTP client** (`webengine_nonet`; together with `nojs`, no net/http
  at all). A deck's https: images are fetched by the browser through
  go-webengine's `Engine.Fetcher` (`browserFetch`), as the preview's are.
- **No fonts** (`webengine_fontsext`, go-slides' `slides_fontsext`).
  `cmd/build` writes the 26 font files, the very bytes `slides` embeds,
  under `/playground/fonts/`. The worker fetches a face the first time a
  slide draws it. The welcome deck downloads Inter Regular and Go Mono.

The exports stay byte-identical to `slides --pdf`, `--pptx` and `--odp`.
`browsertest/export.cjs` saves each format and checks it. With
`NET_PROFILE=bytesPerSecond,latencyMs` it times the first export on Chrome's
emulated link.

Measured on 2026-10-25 with gzip -9 and the default welcome deck. The first
PDF was timed on an emulated 3 MB/s, 40 ms link (the live site's measured
rate) under a machine load of about 12, interleaved:

| export.wasm | raw | gzip | first PDF |
|---|---|---|---|
| go-slides v0.8.1, compiled after the download | 71.0 MiB | 20.9 MiB | 8.3–8.9 s |
| no JavaScript, no network, no fonts; compiled while downloading | 31.2 MiB | 9.7 MiB | 4.6 / 4.8 s |
| … and no renderer: the deck comes rendered | 16.9 MiB | 4.6 MiB | 2.6–2.8 s |

### Video support, on demand

A video in a deck (`![video](media/clip.mp4)`) needs its container read and
its poster frame decoded: go-avkit, mp4ff, go-astits, ebml-go and the audio
codecs under them, about 9 MiB raw (1.9 MiB gzipped) of code. The page's module
does not link it (`cmd/build`'s `ModuleTags`: go-slides' `slides_novideo`).
It is a third module, `video-worker.wasm` (go-avkit's `worker/cmd/avkit-worker`,
12.3 MiB raw, 3.2 MiB gzipped), that a page downloads and starts in a Web Worker the
first time a render asks for a poster. A deck without video never fetches it.

The renderers (the preview's, the export's) register a `video.Provider` that
sends `poster(file, t)` and `probe(file)` to the video worker over a
`MessageChannel` the page hands to each of them (`videohub.go`, `videocall.go`),
so the file goes from worker to worker, never through the page. The messages
are go-avkit's `worker/proto` (v0.1.1): a JSON header and the file or the
picture as a binary payload, answered with the `video.*` codes (`video.limit`,
`video.syntax`, `video.codec`) and the same 64 MiB, box and frame limits as
`slides` (`proto.Clamp`: a request may lower them, never raise them). The worker
is go-avkit's, with its pre-scan of laced blocks (go-avkit/avkit#120, #121) and
its panic recovery. `playground/videoremote` is the client (it keeps the
answers, and sends the file once). The module is fetched from the
page's own origin, so `connect-src 'self'` holds. `browsertest/videoworker.cjs`
checks the on-demand load, the poster, the refusals and the three exports.

Measured and set aside:

- Splitting the module by format: the PPTX and ODP writers are 0.25 MiB of code.
- Brotli: 30 % smaller than gzip, but Chrome 156's `DecompressionStream`
  rejects `brotli` and `zstd`, and Pages serves only gzip.
- Keeping the compiled module in IndexedDB: Chrome throws `DataCloneError`.
- TinyGo 0.41.1: it supports Go only up to 1.26, and the fleet builds with
  1.27.

The overview is patched, not reloaded. The worker sends go-slides'
preview in parts (`editor.Result.Head` and `SlideHTML`). While the head
(the theme's style sheet) is unchanged, the page posts only the slides that
changed into the frame. The frame's own nonce'd script parses them in an
inert `<template>` and swaps them in, so the preview keeps its scroll and
lays out one slide instead of a hundred. When the document must be
replaced (another theme, or back from the slideshow), the frame has
reported its top-most slide and the new document starts there. The
**Theme** picker writes `theme:` into the front matter (YAML or HCL), and
follows it when it is edited by hand.

The editor (go-widgets' `CodeEditor`) has vertical and horizontal scrollbars
and a **Minimap** (a toggle above the editor; errors are red ticks on it).
**Slides** shows a column of slide thumbnails beside the preview, built on
go-widgets' `PageStrip`: the canvas draws the strip (numbers, the current
slide, the scrollbar, the keys) and a transparent third iframe lays the
overview's own slides over its cards, scaled by the browser, so a thumbnail is
the real slide with nothing rasterised and nothing to download. The frame
holds the same head and slides as the preview and takes the same per-slide
patches (`playground/rail.go`); the browser skips the layout of the slides
outside the strip. Clicking a thumbnail moves the editor and the preview to
the slide; the strip follows the caret and the preview's scroll. (Rasterising
the thumbnails with go-webengine in WebAssembly was measured and rejected:
19 ms a slide and 21 MiB of module to download; an SVG slide drawn on a canvas
taints it, so the browser cannot hand the pixels back either.)

The only JavaScript is the page's loader (`layouts/_default/playground.html`)
and the worker's bootstrap; everything else is Go. Building the module is
`go run ./cmd/build` (cobra), run by the deploy, never committed:

```sh
cd playground
GOWORK=off go test ./...                 # the view-model, the scene, the renderer
GOWORK=off go run ./cmd/build            # static/playground/playground.wasm + wasm_exec.js
cd .. && hugo --minify                   # the site, into public/
playground/browsertest/drive.cjs         # headless Chrome (see playground.yml)
```

### Math font and emoji, on demand

go-slides v0.22.0 and v0.23.0 moved the two big data sets of a render behind a
provider: the math font (STIX Two Math, 0.80 MiB, `mathfont.Provider`) and the
Twemoji graphics (4,009 SVGs, 10.1 MB, `emoji.Provider`). The page's module is
built without them (`ModuleTags`: `slides_novideo slides_nomathfont
slides_noemoji`) and the render worker fetches each the first time a render has
a formula or an emoji, so a deck without either never downloads it. Measured
2026-11-15 with `GOOS=js GOARCH=wasm`, gzip -9: playground.wasm 10,505,019 bytes
with go-slides v0.21.1, 10,538,690 with v0.23.0 and the `slides_novideo` tag
alone, **7,819,927** with the three tags (-2.7 MB). Measured live, transfer size
with go-slides v0.24.0: playground.wasm 8,136,679 bytes, and, only when a deck
uses them, the font 838,508 and the emoji pack 1,767,960.

- `cmd/build` writes `fonts/stix-math.otf` (go-tex/math's own bytes, the ones the
  embedded provider serves, with `stix-math.OFL.txt`, its SIL OFL 1.1 licence)
  and `emoji/twemoji.pack` (with `twemoji.LICENSE-GRAPHICS.txt`, CC-BY 4.0, and a
  `NOTICE.txt` with the credit). Both are `-lazy` in the offline cache, so
  landingkit hash-checks and caches them after first use.
- The emoji are ONE file, because 4,009 files are 4,009 requests: a gzip stream
  over all the SVGs (`playground/emojipack`), 1.69 MiB. Measured: 10.1 MB of SVG
  gzipped whole is 1.74 MB; each SVG deflated alone (random access) 4.2 MB; the
  embedded archive 2.16 MB. It is compressed inside because Pages does not
  compress a binary type. It is decoded on first use, bounded (8 MiB file, 16 MiB
  inflated, 8,192 graphics, 256 KiB each).
- `playground/lazyasset` is the helper both use: an `Asset` fetches its file once
  (`Bytes` answers at once: the bytes, or an error that starts the fetch), calls
  its ready function when they arrive, and after a failed fetch answers the next
  ask by fetching again, never by a timer. `cmd/playground-wasm/lazyfetch.go`
  wires an Asset to a provider (`lazyFile`): until the file is here a formula or
  an emoji is its text (`span.math-error`; the character); when it arrives the
  worker registers the provider again and posts `{"assetReady":"<name>"}`, and the
  page's view-model renders the deck once more (`ViewModel.Rerender`). A failure
  tells nobody, so nothing loops: the next render asks again.
- go-slides keeps each slide's HTML between renders. Since v0.24.0 its
  `RenderCache` re-renders only the slides that fell back for lack of a provider,
  once `mathfont.Register` or `emoji.Register` is called again: the worker
  registers the provider again when a file arrives and when a fetch fails, so the
  next render writes those slides again (and asks again).
- An export has no page to render again: a deck with a `$` or an emoji waits (8 s)
  for the file in its render worker, and is refused if it cannot be had.
- The worker checks what it fetches: `cmd/build` writes the exact size and
  SHA-256 of both files into the module (`cmd/playground-wasm/assets_gen.go`,
  generated before the module is compiled and committed; `TestAssetsGenIsCurrent`
  turns a stale copy red). The fetch reads no more than that size, and an
  `lazyasset.Asset` refuses any body that is not exactly the file, as a failed
  fetch (no loop: the next render fetches again), so a provider never sees
  unverified bytes, whatever the offline cache did.
- The render worker's script is always `/playground/worker.js`, so in another
  language's page (`/fr/playground/`) its fetches are controlled by the English
  page's service worker, which a visit to `/fr/` alone has not installed: there
  the font and the pack come from the network and the browser's HTTP cache, not
  the offline cache (the kit's hooks say so).
- The welcome deck has no formula and no emoji (`TestWelcomeNeedsNoLazyFile`): a
  first visit fetches neither, and the offline cache's kit, which says no first
  visit may fetch a lazy file, holds. `browsertest/lazyassets.cjs` drives the
  rest in Chrome: no fetch for a deck without; one for a deck with, text until it
  arrives and drawn after; a failed fetch leaves the text, no loop, and the next
  render fetches again.

### Icons: the subset the playground draws

The ribbon's glyphs are Iconoir's (MIT). go-icons/iconoir embeds its whole set
(about 1500 SVGs) in one `embed.FS`, which a linker cannot cut down, so the
playground links only the 46 it draws: `playground/icons` is generated by
`go generate ./icons` (`cmd/iconsgen`, which reads the names the sources pass to
`icon`, `act`, `view` and `group`, and fails when one is missing) with the licence
in `icons/ICONOIR-LICENSE`, and handed to `toolkit.SVGIcon`. Since go-widgets/toolkit
v0.379.0 nothing else pulls the set in (it moved to `toolkit/iconoir`);
`TestNoIconSetInTheModules` checks `go list -deps` of the page's module, the export
engine and the playground package. playground.wasm, gzip -9, three tags: 7,861,588
bytes before, 7,660,805 after.

## Offline, and the "newer version" prompt

The playground keeps its wasm (7.8 MiB gzipped: 8,136,679 bytes transferred,
measured live with go-slides v0.24.0; the font and the emoji pack are not in it), `wasm_exec.js`, the render
worker, the loading pictures and its pages in the browser's Cache Storage, so a
returning visitor starts without the network. It is
[landingkit's `wasmcache`](https://github.com/go-fleettools/landingkit#an-offline-cache-for-a-playgrounds-wasm-landingkit-wasmcache),
shared with the other playgrounds, wired in by:

- `.github/actions/wasmcache`, run by `deploy-pages.yml` (and by
  `playground.yml`, so every browser test drives the site that ships) on the
  BUILT site: one service worker per language's playground (a worker controls
  only the directory it is served from), each file's SHA-256 inside it, the
  deploy's commit as the version (`?v=` on the page's URLs);
- `layouts/_default/playground.html`: the page loads `wasmcache-client.js` and,
  once the editor is up, starts it (guarded: a site built without the step is
  the page it was). `goSlidesSaveNow` (`cmd/playground-wasm/store.go`) is its
  `beforeReload`: the journal and the project are saved first, and the page
  restores them after the reload.

What a visitor sees: the first visit downloads as before and installs the cache
in the background once the editor is ready; later visits start from the cache
(each read is checked against the hash: a corrupt or truncated entry is dropped
and the network answers); when a newer deploy is out (the page asks
`wasmcache.json`, `cache: no-store`, at start, when the tab is shown again and
every ten minutes) a non-blocking "A new version is available." appears, in the
page's language (12), with Reload and Later, and nothing reloads by itself. The
export engine and the fonts are kept when first used, not at install. The old
build's cache is deleted once the new one is active.

What it does not reach: the CSP is unchanged (`connect-src 'self'`, `frame-src`
for the git frame's origin; `TestPlaygroundOfflineCache` pins it). The worker is
an allowlist of the build's files: the git frame (another origin), `/api/*`
(server mode's `slides-gitd` calls), any request with an `Authorization` header
and any POST never go through it, and behind a sign-in (server mode) the files
are fetched without credentials, so a redirect to the login fails the install
and nothing is stored. `playground/browsertest/wasmcache-hooks.cjs` is this
page's part of the shared kit (`landingkit wasmcache testkit`), run by
`playground.yml` in English and French;
`playground/browsertest/wasmcache-bench.cjs` times the editor ready, cold
against warm.

## Self-hosting

Each release (`vX.Y.Z`) attaches `go-slides-site-vX.Y.Z.tar.gz`: this site,
playground included, built for the root of a domain, with `.br` and `.gz`
beside every compressible file. `release.yml` builds it with
`playground/cmd/bundle`, reproducibly (sorted entries, owner 0, fixed modes,
the tagged commit's time), and attaches its `.sha256`. `selfhost/` holds the
Caddy configuration the [self-hosting guide](https://go-slides.github.io/docs/latest/self-hosting/)
explains: `Caddyfile.playground` (automatic HTTPS, precompressed files, the
headers in `headers.caddy`), `Caddyfile.oidc` and `oauth2-proxy.cfg` (an
OpenID Connect sign-in in front of the playground and `slides -s`), and
`Caddyfile.gitd` (the playground in server mode behind slides-gitd).

**The session cookie and the sign-in redirect** (`playground/browsertest/cookie.cjs`,
the `cookie` job of `playground.yml`, #103). slides-gitd's cookie is
`__Host-gitd; Secure; HttpOnly; SameSite=Strict`. Over https, WebKit, Firefox
and Chromium (Playwright's builds) all store it, keep it out of `document.cookie`
and send it on every same-site request. `SameSite=Strict` means the first
request after a sign-in that came back from the identity provider (another
site) may arrive without it: Firefox and WebKit leave it out even when the
provider redirects straight back, all three leave it out when the provider's
login form posts back, and a reload of that landing page repeats the omission.
A person sees nothing, because the page is static and public and the pane's own
first call, `GET /api/git/session`, is same-site and carries the cookie in all
three. Two rules follow: never make the HTML page itself depend on that cookie
(keep `/api/git/*` the only thing that reads it), and if a deployment must,
point oauth2-proxy's return address at a small same-site page that navigates on
(`location.replace("/page")`): the page it navigates to receives the cookie in
all three engines. The
[self-hosting guide](https://go-slides.github.io/docs/latest/self-hosting/)
says the same for people deploying it.

## The design is not here

It comes from the shared Hugo module
[`go-fleettools/landingkit`](https://github.com/go-fleettools/landingkit),
pinned in `go.mod`. `kit.go` exists only so that `go mod tidy` (which Renovate
runs after every bump) keeps that requirement: a Hugo site has no Go code.

The kit (v0.5.0) adds two things to this site:

- **The hero is a carousel.** The kit's `hero-carousel.html` runs over the
  `[[params.hero.cards]]` in `hugo.toml`:
  - the terminal, first, so the first paint and its LCP are unchanged; it
    lives in `layouts/partials/hero-terminal.html`;
  - a picture of the playground, `static/img/hero/playground.webp`;
  - four of the loading carousel's pictures (`/playground/cards/<n>.jpg`,
    rendered by the deploy);
  - a VS Code card.

  `playground/browsertest/hero.cjs` drives it in CI.
- **The mantra strip.** `LICENSE=BSD-3-Clause` and `CGO_ENABLED=0` sit under
  the top bar. The playground page, a `playground` layout, has no strip.
- **A Digital Commons band** (landingkit v0.28.0, v0.29.0). It sits beside the
  "Fork me on GitHub" corner ribbon on the landing (`layouts/index.html` calls
  `fork-ribbon.html`, which emits the band); the playground page has neither
  ribbon, and only carries the band's stylesheet rule. The band is on by
  default and `[params.commons] url = ""` turns it off. The strip's chips are
  in the kit's order since v0.27.0 (`CGO_ENABLED=0` first).

## The colours are read, not chosen

`[params.brand]` in `hugo.toml` is the output of
`landingkit brand static/img/logo.svg`. go-slides is in the **document
family** (go-odf, go-richdoc, go-rtf, go-docutils, go-ooxml, go-tex) and takes
its `#4F46E5 → #1E1B4B`. The logo and favicon are `go-slides/brand`'s
`svg/color/go-slides.svg`.

## What the page claims

go-slides/slides is released as v0.31.1. The status line in the hero, the
`status` of each repository and the `when` of each output in `hugo.toml` say
so; they change together at each release. An output marked **planned**
is not built.

| Workflow | What |
| --- | --- |
| `deploy-pages.yml` | builds on pull requests; on `main` deploys to Pages, then fetches the live URL and fails unless Hugo generated it |
| `ci.yml` | the site builds and names every repository |
| `links.yml` | every link of the built site resolves (`landingkit links`) |
| `docs.yml` | the organisation's repositories are all on the landing and the profile (`docscan`) |
| `playground.yml` | the playground's tests, its module and size budget, and headless Chrome driving the built page |
| `release.yml` | on a tag, the self-hosting tarball and its digest, attached to the release; on a pull request that touches the bundler, the tarball is built only |
| `selfhost.yml` | every Caddyfile in `selfhost/` validates with Caddy v2.11.7 |

BSD-3-Clause.
