# Spectator view

Start the local game with `go run ./cmd/openemergence serve -seed 6 -llm stub`. Open the URL printed by the server.

- Drag to pan. Scroll over the map to keep the point beneath the mouse in view, or use − and + to zoom around the center. Fit frames the whole world. When a dimension fits, the camera centers that axis.
- Click a villager for their activity, needs, plan, memories and relationships. Click empty ground to deselect. The Inspector button toggles the panel. Escape closes the menu or inspector.
- Use Follow to track the selected villager. Panning, changing zoom or changing selection stops following. A gold ring marks the selected villager. Hover and selection names take priority over activity icons in crowded areas. Icons hide below 75% zoom.
- Fullness is 100 minus hunger. Current activity and plan step can differ. The history groups identical descriptions by game day, with the time of the latest occurrence. Direction labels use the current position. Nearby field or berry targets are inferred from the destination.
- Events shows the latest 50 feed entries, newest first. Mint marks conversations and gold marks notable events. The feed uses remembered dialogue when the speaker has a matching talk decision and memory. Other talk entries retain the decision text.
- The ••• menu contains Rain and Save.

## Chromium captures

| View | Map viewport in CSS pixels |
| --- | --- |
| [1920 × 1080](wide.png) | 1920 × 1016 |
| [1366 × 768 with villager details](laptop.png) | 1046 × 704 |
| [1366 × 768 with events](events.png) | 1046 × 704 |
| [390 × 844](small.png) | 390 × 740 |
| [390 × 844 with drawer](phone.png) | 390 × 394 |

[Following Nila at tick 468](follow.png) shows grouped memories, directions and the current plan step.

The table captures use seed 6 around the start of the first morning. For a short run to that point, use a temporary save.

```sh
dir=$(mktemp -d)
go run ./cmd/openemergence run -seed 6 -llm stub -ticks 36 -save "$dir/watch.json"
go run ./cmd/openemergence serve -load "$dir/watch.json" -llm stub
```
