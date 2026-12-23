# Goal
OpenEmergence goal 5, "a village you can play with": the owner opens an admin panel in the browser and changes the running village (its rules, its food, its weather, its people and the brain that drives them), sees what happens, and compares an AI village with the built-in one. It runs as a container on any Docker Swarm.

## How a person uses it
- Same commands and flags as goal 4. `openemergence serve` on your own computer opens the village with the panel available at once.
- With a password set (`--admin-password-file FILE` or `OPENEMERGENCE_ADMIN_PASSWORD`), anyone with the address can watch, and only somebody who logs in can change anything. Pause, speed, rain and save then need the login too. Started on an address other machines can reach without a password, it serves the watching page only and says so in the log.
- The **admin panel** (a side panel on a desktop, a tab on a phone) has:
  - **Rules**: every game number with its name, unit, default and allowed range, changeable while the village runs. Changed ones are marked, and one button puts them back.
  - **World**: add food, wood, stone or fish to the storehouse; add a villager; feed or wake the selected villager; rain; start a new world with a chosen seed, number of villagers and set of rules.
  - **Brain**: switch the whole village between the stub and an AI model, or give one selected villager the AI while the others keep the stub. Shows the model, how long answers take, how many failed, and what the selected villager was told and answered.
  - **Saves**: save under a name, list, load, download.
- Everything done in the panel appears in the feed (`admin: added 20 food`), so a watcher can tell it from the village's own work.
- `openemergence rules > rules.json` writes the numbers; `run`, `serve` and the panel's new world take such a file. An unknown name or a value out of range is refused with a clear message.
- `openemergence compare --llm URL --model NAME --seeds 1-5 --ticks 1440` plays the same worlds with the stub and with the model and prints them side by side: alive, starved, starved while food was in store, houses, births, questions asked and answers failed.

## Success looks like
1. **Play with it**: with `openemergence serve`, a person adds food, changes a rule, adds a villager and starts a new world from the panel, and sees each one happen on the map and in the feed.
2. **Watchers can't touch it**: with a password set, every request that changes something is refused without the login, also when sent by hand with `curl`, and works after it. Wrong passwords are slowed down.
3. **AI and stub side by side**: against a fake model, `compare` prints both columns for every seed, and the panel switches the village and a single villager between stub and model while it runs.
4. **The AI decides for itself**: the model is told its villager's hunger, energy and health, the food it carries, the nearest food it knows of with the distance, the village's stock and how many days it lasts, and what it may do. No rule corrects its choice, except the **safety net**: a switch, on by default, that sends a starving villager to food it can reach. With the net off a villager can starve through its own choices. `compare` says which setting was used.
5. **It runs in a container**: `docker build` and `docker run` start it as a user other than root, `/healthz` answers, and after the container is replaced the village goes on from its last autosave on the mounted volume.
6. **It fits a swarm**: `docker stack config -c deploy/stack.yml` accepts the example stack: one replica, a named volume for the saves, the password as a Docker secret, a health check, memory and CPU limits, and labels for a Traefik proxy on an external network. Host name, network, image version and model address are variables with example values.
7. Goal 4's outcomes still hold.

## Facts about the target
OpenEmergence is an original game, so this section is the game's own rules.
- The **stub** is the built-in brain: free, fast and exactly repeatable. It is the baseline an AI is compared with, and it plays by simple rules.
- A **model** is any OpenAI-compatible server (`--llm`, a base URL ending in `/v1`), as in goal 3. A key, when the server needs one, comes from `OPENEMERGENCE_LLM_KEY` and never appears in the page, the log, a save or the feed. The model's address is set where the server starts, not in the browser.
- A rule changed in the panel counts from the next tick.
- Admin changes are part of the save and the replay: replaying a world with its recorded admin changes gives the same state hash.
- A world touched by an admin is marked so in its metrics, and `compare` never uses such a world.

## Conventions
- The page works behind a proxy that ends HTTPS, and at a host name of its own. The login is a session cookie that scripts can't read and other sites can't use.
- The panel works in the desktop and the phone layout.
- One process serves one village: a second replica is not supported, and the stack file says so.

## Done means
- CI runs outcomes 2 to 7.
- A release on tag `v0.5.0`: the linux x86_64 binary on GitHub Releases with the CHANGELOG section as notes, and the release workflow publishes the image `ghcr.io/<owner>/<repository>` with the version as its tag.
- The README has a chapter on the admin panel, one on `compare`, and one on running it in a swarm: making the secret, setting the variables, deploying, updating, and going back a version.
- Putting it on a real swarm is done by a person after the release and is not part of this goal.

## Non-goals
Accounts or roles beyond watcher and admin; several villages in one server; a better food balance (the next goal); setting the model's address or key in the browser; new sprite art.

## Constraints
- Go 1.22 or newer, standard library only on the server.
- Frontend: plain JavaScript and the vendored PixiJS v8 with the pixel art in `web/art/`. No Node toolchain, no bundler, no CDN at runtime.
- Tests never call a real model.
- No real host names, addresses, passwords or keys in the repository: examples use `example.com`.
- Never commit build output, binaries, saves or metrics files.
