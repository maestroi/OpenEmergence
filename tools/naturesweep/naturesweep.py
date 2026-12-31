#!/usr/bin/env python3
"""naturesweep — play nature worlds through the built binary and print outcomes.

The goal-8 free numbers are rules (GOAL.md: every number is a rule; M6's
tuning order is tree_days, plant_below, hen_feed, hen_eggs). This harness
plays many rule combinations in parallel against one prebuilt binary and
prints one row per combo x seed: survivors and the state hash. Use it to
choose a value by a target, then confirm the winner on seeds the sweep did
not use. One combo per run, so the pool runs them all at once.

Usage: naturesweep.py BIN SEEDS TICKS VILLAGERS SCALE [--fix name=v,name=v]
       [--axis name=v,v ...] [--nature N] [--town N]
  BIN       a prebuilt openemergence binary (run subcommand, stub brain)
  SEEDS     comma-separated seeds (e.g. 1,2,512)
  AXIS      rule axes to sweep, e.g. --axis tree_days=2,4,6,8
  FIX       rules every run carries (e.g. --fix disasters=0)
Prints: combo | seed | survivors | state
Exit 0 even when a world ends badly — read the rows.
"""
import itertools
import os
import re
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor


def parse_args(argv):
    seeds = [int(s) for s in argv[0].split(",")]
    ticks, villagers, scale = int(argv[1]), int(argv[2]), float(argv[3])
    fix, axes, nature, town = [], {}, None, None
    i = 4
    while i < len(argv):
        a = argv[i]
        if a == "--fix":
            fix = [p for p in argv[i + 1].split(",") if p]
            i += 2
        elif a == "--axis":
            name, vals = argv[i + 1].split("=")
            axes[name] = [int(v) for v in vals.split(",")]
            i += 2
        elif a == "--nature":
            nature = int(argv[i + 1])
            i += 2
        elif a == "--town":
            town = int(argv[i + 1])
            i += 2
        else:
            sys.exit("naturesweep: unknown arg " + a)
    return seeds, ticks, villagers, scale, fix, axes, nature, town


def rules_doc(fix, axes_combo, nature, town):
    rules = list(fix)
    if nature is not None:
        rules.append("nature=%d" % nature)
    if town is not None:
        rules.append("town=%d" % town)
    rules += ["%s=%d" % (k, v) for k, v in axes_combo.items()]
    return '{"rules":[%s]}' % ",".join('{"name":"%s","value":%s}' % (p.split("=")[0], p.split("=")[1]) for p in rules)


def main():
    binpath, argv = sys.argv[1], sys.argv[2:]
    seeds, ticks, villagers, scale, fix, axes, nature, town = parse_args(argv)
    keys = sorted(axes)
    combos = [dict(zip(keys, c)) for c in itertools.product(*(axes[k] for k in keys))] or [{}]
    cores = max(1, (os.cpu_count() + 1) // 2)
    jobs = [(c, s) for c in combos for s in seeds]

    def run(job):
        combo, seed = job
        with tempfile.NamedTemporaryFile("w", suffix=".json", delete=False) as f:
            f.write(rules_doc(fix, combo, nature, town))
            path = f.name
        try:
            p = subprocess.run(
                [binpath, "run", "--seed", str(seed), "--ticks", str(ticks),
                 "--villagers", str(villagers), "--resource-scale", str(scale),
                 "--rules", path],
                capture_output=True, text=True, timeout=600)
        finally:
            os.unlink(path)
        surv = re.search(r"^survivors: (\d+)", p.stdout, re.M)
        state = re.search(r"^state: ([0-9a-f]+)", p.stdout, re.M)
        label = ",".join("%s=%d" % (k, combo[k]) for k in keys) or "(defaults)"
        return ("%s | %d | %s | %s" % (label, seed,
                surv.group(1) if surv else "RUN-FAIL:" + p.stderr.strip()[:80],
                state.group(1) if state else "-"))

    with ThreadPoolExecutor(cores) as ex:
        for row in ex.map(run, jobs):
            print(row, flush=True)


if __name__ == "__main__":
    main()
