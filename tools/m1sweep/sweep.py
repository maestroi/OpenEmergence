#!/usr/bin/env python3
"""m1sweep — rank the M1 economy knob shapes on the seed-1 4320-tick stub run.

The free ledger numbers live in sim.Economy (internal/sim/economy.go, env
overrides OE_*); this harness runs many knob combinations in parallel against
one prebuilt binary and scores each on the GOAL outcome-1 legs (nobody
starved, >=3 houses, pop >=25, survivors >=25) plus the landed day-20 house
floor (TestHouseFinishesByDay20InStockRun's shape: a house done by day 20).

Usage: m1sweep.py BIN SEEDS [axis=value ...]   (axes: sustain,sustf,hold,bankh,suppress,roomfix,adjdep,takemat)
Prints one ranked row per combo: legs, surv, houses, popMax, starved, maxFish,
maxFood+Fish, houseDay (first day index with a done house, -1 = none).
"""
import itertools
import json
import os
import re
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor

AXES = {
    "sustain": [0, 1, 2, 3, 4],
    "sustf": [0, 1],
    "hold": [2, 4, 6],
    "bankh": [65, 80],
    "suppress": [0, 1],
    "roomfix": [1],
    "adjdep": [1],
    "takemat": [1],
    "hut": [0, 1, 2],
    "shore": [0, 1],
}

ENV = {
    "sustain": "OE_SUSTAIN",
    "sustf": "OE_SUSTF",
    "hold": "OE_HOLD",
    "bankh": "OE_BANKH",
    "suppress": "OE_SUPPRESS",
    "roomfix": "OE_ROOMFIX",
    "adjdep": "OE_ADJDEP",
    "takemat": "OE_TAKEMAT",
    "hut": "OE_HUT",
    "shore": "OE_SHORE",
}


def combos():
    keys = list(AXES)
    for vals in itertools.product(*(AXES[k] for k in keys)):
        yield dict(zip(keys, vals))


def run_one(binary, seed, knob, outdir):
    env = dict(os.environ)
    for k, v in knob.items():
        env[ENV[k]] = str(v)
    tag = f"s{seed}-" + "-".join(f"{k}{knob[k]}" for k in sorted(knob))
    mfile = os.path.join(outdir, tag + ".json")
    env["OE_METRICS"] = ""  # unused; keeps the env surface explicit
    try:
        p = subprocess.run(
            [binary, "run", "--seed", str(seed), "--ticks", "4320", "--metrics", mfile],
            env=env, capture_output=True, text=True, timeout=300,
        )
    except subprocess.TimeoutExpired:
        return None
    if p.returncode != 0:
        return None
    sv = None
    for line in p.stdout.splitlines():
        m = re.match(r"^survivors: (\d+)$", line)
        if m:
            sv = int(m.group(1))
    try:
        with open(mfile) as f:
            days = json.load(f)["days"]
    except Exception:
        return None
    houses = max((d["buildings"]["house"] for d in days), default=0)
    popmax = max((d["population"] for d in days), default=0)
    starved = sum(1 for d in days for x in d.get("deaths", []) if x.get("cause") == "starved")
    fish = max((d["stock"]["fish"] for d in days), default=0)
    ff = max((d["stock"]["food"] + d["stock"]["fish"] for d in days), default=0)
    houseDay = -1
    for i, d in enumerate(days):
        if d["buildings"]["house"] >= 1:
            houseDay = i
            break
    births = sum(d["births"] for d in days)
    return {
        "seed": seed, "knob": knob, "surv": sv, "houses": houses,
        "popMax": popmax, "starved": starved, "fish": fish, "ff": ff,
        "houseDay": houseDay, "births": births,
    }


def main():
    binary, seeds = sys.argv[1], [int(s) for s in sys.argv[2].split(",")]
    for a in sys.argv[3:]:
        k, v = a.split("=")
        AXES[k] = [int(x) for x in v.split(",")]
    outdir = tempfile.mkdtemp(prefix="m1sweep-", dir="/tmp/opencode")
    par = (os.cpu_count() + 1) // 2  # at most half the cores (loop instruction)
    results = []
    with ThreadPoolExecutor(max_workers=par) as ex:
        futs = []
        for seed in seeds:
            for knob in combos():
                futs.append(ex.submit(run_one, binary, seed, knob, outdir))
        for f in futs:
            r = f.result()
            if r:
                results.append(r)
    for r in results:
        r["legs"] = (r["starved"] == 0) + (r["houses"] >= 3) + (r["popMax"] >= 25) + ((r["surv"] or 0) >= 25)
        r["floor"] = 0 <= r["houseDay"] <= 19
    results.sort(key=lambda r: (-r["legs"], -int(r["floor"]), -(r["surv"] or 0), -r["houses"], -r["popMax"]))
    for r in results[:60]:
        k = r["knob"]
        print(f"legs{r['legs']} floor{int(r['floor'])} seed{r['seed']} surv{r['surv']} house{r['houses']}@{r['houseDay']} "
              f"pop{r['popMax']} starv{r['starved']} fish{r['fish']} ff{r['ff']} births{r['births']} | "
              f"sustain{k['sustain']} sustf{k['sustf']} hold{k['hold']} bankh{k['bankh']} suppress{k['suppress']} "
              f"roomfix{k['roomfix']} adjdep{k['adjdep']} takemat{k['takemat']}")
    print(f"# {len(results)} runs, outdir {outdir}")


if __name__ == "__main__":
    main()