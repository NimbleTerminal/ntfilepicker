# `ntfilepicker` CHANGELOG

## v0.2.2 (2026-12-13)

* The library builds for js/wasm with upstream modules alone. The filter edits
  with its own line editor in place of `bubbles/textinput`, whose
  `atotto/clipboard` dependency has no js/wasm build; it was linked but never
  used, as the filter took pastes only from the terminal. The editing keys are
  unchanged, except that Ctrl+W on the first word of the filter now keeps a
  space typed before it.
* Update to `nimbleterminal.dev/booba` v0.14.0 and upstream Bubble Tea v2.3.0,
  which builds for js/wasm. Remove `wasm.work` and its Bubble Tea and clipboard
  forks: the browser demo is a plain js/wasm build of the examples module.
* Deploy only the `ntwebterm/` runtime, not booba's legacy `ghostty-web/` alias,
  and link ntwebterm's license notices from the site footer.
* Refresh Go dependencies in both modules, including bubbles v2.2.2, lipgloss
  v2.1.1 and x/ansi v0.12.0, and regenerate dependency notices; update
  govulncheck to v1.11.0 and GitHub Actions to Go 1.27.5.

## v0.2.1 (2026-11-04)

* Migrate the demo and asset tool to `nimbleterminal.dev/booba` v0.12.1
  (github.com/nimbleterminal/booba), and use its ntwebterm browser assets.
* Refresh Go dependencies in both modules and the WASM workspace, and regenerate
  dependency notices; update govulncheck to v1.9.0.
* Update GitHub Actions to setup-node v7 and Go 1.27.3.

## v0.2.0 (2026-10-28)

* Add `PathPicker`, a compact path completer with directory navigation, fuzzy
  filtering, shell quoting, configurable keys and styles, and an example in
  `examples/pathpick`. The existing `Model` is unchanged.
* Add a Path picker mode to the web demo, with action buttons, quoted results,
  and a Node smoke test over the pretend filesystem.
* Update Go dependencies in both modules, including go-booba v0.10.7 and
  Bubble Tea v2.1.1, and refresh the dependency notices.
* Fix gaps in the web demo's box-drawing borders through go-booba's updated
  ghostty-web renderer.

## v0.1.0 (2026-10-19)

First release.

* Extract gloss's file chooser (`internal/browse` at gloss e21ce3f) as its own
  module. The package is `ntfilepicker`; its test harness, script options and
  playground are internal (`internal/pickertest`, `internal/pickercfg`,
  `internal/cmd/play`) until the harness has a public API of its own.
* Add `WithUnchoosableNote`: the details of a file that cannot be chosen no
  longer say "gloss cannot show this file", but "This file cannot be chosen"
  or what the host sets.
* Add `examples/pick`, a complete chooser that prints the chosen path, and
  use it for the VHS recordings in place of gloss.
* Add a browser demo: `examples/demo` runs the chooser over a pretend home
  folder, natively and as WASM through booba, with a layout picker, action
  bar, and a Node smoke test. Examples are now a module of their own; the
  harness's in-memory filesystem moves to `internal/memfs` to share with it.
