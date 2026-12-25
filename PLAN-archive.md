# Plan archive (finished increments moved out of PLAN.md)

## Ladder

- [x] fix: the served page draws the water the world has. Both goal-2 censuses are red on this tree and stop at `water bank pixels 0`: the served seed-1 map shows grass, trees, field and buildings but no water, while the same `/api/state` carries 195 water tiles spread over x 0-63, y 1-56 and the atlas sheets are unchanged (`web/art/edges.png` still holds the bank colour (244,207,135)) — a regression in the page's water draw (the edges-bank frame path in `web/app.js`, `edges.water+water`), not a stale pin. Restore the water draw; if and only if the atlas re-pack legitimately moved the bank frame, re-point the census at the drawn bank's measured night blend keeping the assertion's shape (>1000 px at the exact colour ±3, never a colour count). (check: `sh checks/M1.sh && sh checks/M3.sh`)
