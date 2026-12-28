# Goal
The panels of the OpenEmergence page are built from one set of ready-made parts: buttons, lists, tabs and boxes that already
have the right size, keyboard control and place on a phone. This goal brings the set in and moves two panels over to it:
**Families** and the **villager's panel** with the life story.

## How a person uses it
- Everything they could do in those two panels they still do, in the same words and with the same buttons. `openemergence
  serve` still is one program that needs no internet.
- On a phone a panel is a sheet that comes up from below, scrolls by itself and closes with a button, with Escape or by
  pressing beside it. On a wide window it stands at the side and never covers a button of the header.
- With the keyboard: Tab goes through everything in the order it is seen, a closed panel gives the focus back to the button
  that opened it, and Escape goes back one step.
- While the village runs and the lists get new numbers every second, the focus stays on the same row, the list stays where it was
  scrolled to, and text that is being typed or marked stays.

## What it is
- **The parts** are Web Awesome 3.16.0 (npm package `@awesome.me/webawesome`, MIT licence, plain web components). Only the
  files that are used are copied into `web/vendor/webawesome/`, with its licence and a script that copies them again from
  the package. They are served by the program itself, like PixiJS.
- **One theme** for the whole page in one file: the game's colours, its letters, square corners and pixel look, set through
  the variables of Web Awesome. It must look like the game, not like an office program.
- **One way to refresh a list**: a small helper in `web/` that keeps the row of the same person or family and changes only what
  is different. Both panels use it for every list that is refreshed.
- **A page for whoever builds the next panel**: `web/PANELS.md`, one page: which part to use for what, how the theme and
  the list helper work, with one short example that runs. The library's own guide for the parts that are used is kept beside it.
- **A layout check that measures**: one script that opens every panel of the page (Families with a tree, Discoveries, villagers,
  villager, admin and the page with everything closed) at both sizes and measures what a person would call broken:
  - text that is cut off, also with "…", or that sticks out of its box, and a word broken over two lines;
  - something that can be pressed and is smaller than 44x44 pixels on the phone;
  - something that can be pressed and lies under something else. A sheet that is open on the phone may cover what is behind it;
  - the page scrolling sideways, and any error in the page.

  Each fault is one line: the size, the panel, the element, what is wrong and the text or pixels. The same fault in many rows
  of a list is one line. A new panel is added to it with one line, and `web/PANELS.md` says how.
- The map, the tree's lines and what the server sends stay as they are.

## Success looks like
At 1280x800 and at 390x844, in a real browser, with a village of 400 days (seed 1, `--llm stub`) that keeps running.
1. **Nothing is lost**: every check about families, the villager's panel and life stories that passed before still passes. Where
   a check looks for an old element, only the way it finds that element may change, never what it asks.
2. **Size and place**: everything that can be pressed in the two panels is at least 44x44 pixels on the phone, no text is cut
   off or sticks out of its box, nothing covers something else that can be pressed, and the page itself never scrolls sideways.
   The layout check finds nothing in these two panels. In the rest of the page it accepts only faults that were already there
   before this goal, from a list in `checks/` that names each one; a fault that is not on the list fails, and so does a line on the
   list that is no longer true.
3. **It stays put**: with the focus on a row in the middle of the list of families, and with the list scrolled halfway, both
   are the same after 30 refreshes in which numbers changed. The same holds for the feed of a life story and for a text field.
4. **Keyboard**: 60 times Tab in each panel reaches every button and never falls back to the page's body in between; Escape and
   closing do what is written above.
5. **No outside requests**: with the network watched, the page asks only its own server, also for icons and letters. What was
   added is at most 600 KB, uncompressed, and the page can be used within one second after loading from the same machine.
6. **The layout check can be trusted**: with one fault of each kind put into the open page on purpose (a cut-off text, a broken word, a
   small button, a covered button, a page that is too wide, a page error) it names that fault, each at both sizes. It does this
   itself on every run.
7. **The game is untouched**: the state hash of seeds 1, 2 and 3 after 14400 ticks is the one from before this goal.

## Facts about the target
- Web Awesome, tried in headless Chrome at 390x844 from a plain web server: button, drawer and tabs work from the files in
  `dist-cdn/` with `<script type="module">`, without a build step, with no request to another site and no errors.
- `button`, `drawer`, `dialog`, `tab-group`, `tab`, `tab-panel`, `details`, `card`, `badge`, `divider`, `tooltip`, `callout` and
  `input` with everything they load are 91 files and 418 KB. The default theme is 17 KB more.
- A standard button is 43 pixels high there and a small one 38, so the theme has to set the height.
- Its icon part gets icons from another site unless it is given icons of its own.
- Its guide for AI tools is in the package: `dist-cdn/skills/webawesome/SKILL.md` with one page for each part under `references/`.
- The page today: plain JavaScript without a build step, about 4000 lines in `web/`; `families.js` and `person.js` make the
  two panels, and the page is served from files inside the program.

- Such a layout check was tried on the page with families in it, in headless Chrome: all panels at one size take about 6 seconds,
  and the two sizes can run side by side. It found real faults that all other checks had passed. It has to look into the shadow
  roots of web components, and it has to leave out what is scrolled out of view when it asks what covers a button.

## Conventions
- The names, texts and order in the panels stay the same. New panels use the parts; the other panels follow later.

## Done means
- The layout check and a script for outcomes 3 to 5 under `checks/`, in a real browser, listed in CHECKS.md. The layout check
  takes at most one minute, the other at most two.
- The README names the library and its licence; a line under "Unreleased" in the CHANGELOG.
- `./verify.sh` passes. One branch, ready for a pull request to `main`. No release.

## Non-goals
Moving or repairing the other panels (admin, Discoveries, feed, header), which are only measured; a new look for the game; new features; Vue, React, Tailwind or a build step.

## Constraints
- Go 1.22 or newer with the standard library only; plain JavaScript, PixiJS and Web Awesome. No other dependencies, and nothing
  loaded from another site.
- Tests never call a real model.
- Never commit binaries, saves or pictures from a check.
