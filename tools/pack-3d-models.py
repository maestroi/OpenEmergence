#!/usr/bin/env python3
"""Cut the 3D view's models out of the full asset packs.

    python3 tools/pack-3d-models.py [PACKS] [OUT]     default: 3dassets 3dmodels

The Quaternius packs (CC0) are 800 MB; the view uses some 45 files of them, and
of those neither textures nor most animations. This reads from web/3d/ which
models and movements are used and writes only those, under the same names, so
that the page finds them at the same address. Shapes, colours and the movements
that are kept are copied byte for byte. Beside each model stands NAME.gz, which the
server sends instead: a quarter of the size on the way. Run it again when
registry.js or people.js names a new model. docs/GAME-UI.md says where a server
looks for the folder.
"""
import base64, gzip, json, re, shutil, struct, sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
RTS, LIB = "Ultimate Fantasy RTS - Aug 2022", "Universal Animation Library 2[Standard]"
MEN, WOMEN = "Ultimate Modular Men- Feb 2022", "Ultimate Modular Women - April 2022"
KEEP = ("POSITION", "NORMAL", "JOINTS_0", "WEIGHTS_0")
SIZE = {5120: 1, 5121: 1, 5122: 2, 5123: 2, 5125: 4, 5126: 4}
WIDE = {"SCALAR": 1, "VEC2": 2, "VEC3": 3, "VEC4": 4, "MAT4": 16}


def read(path):
    raw = path.read_bytes()
    if raw[:4] == b"glTF":
        n = struct.unpack("<I", raw[12:16])[0]
        return json.loads(raw[20:20 + n]), [raw[28 + n:]]
    g = json.loads(raw)
    return g, [base64.b64decode(b["uri"].split(",", 1)[1]) for b in g["buffers"]]


def cut(g, bins, clips=(), skeleton_only=False):
    """g with one new buffer that holds only what is still used."""
    out, views, accs, seen = bytearray(), [], [], {}

    def take(i, count=None):
        if (i, count) in seen:
            return seen[i, count]
        a = dict(g["accessors"][i])
        v = g["bufferViews"][a["bufferView"]]
        n, row = count or a["count"], SIZE[a["componentType"]] * WIDE[a["type"]]
        at, step = v.get("byteOffset", 0) + a.get("byteOffset", 0), v.get("byteStride", row)
        assert "sparse" not in a
        while len(out) % 4:
            out.append(0)
        start = len(out)
        for k in range(n):
            out.extend(bins[v["buffer"]][at + k * step:at + k * step + row])
        views.append({"buffer": 0, "byteOffset": start, "byteLength": n * row})
        a.pop("byteOffset", None)
        a.update(bufferView=len(views) - 1, count=n)
        accs.append(a)
        seen[i, count] = len(accs) - 1
        return len(accs) - 1

    few = 3 if skeleton_only else None  # the library's own body is never drawn: one triangle of it
    for m in g.get("meshes", []):
        for p in m["primitives"]:
            p["attributes"] = {k: take(i, few) for k, i in p["attributes"].items() if k in KEEP}
            p.pop("targets", None)
            if few:
                p.pop("indices", None)
            elif "indices" in p:
                p["indices"] = take(p["indices"])
    for s in g.get("skins", []):
        if "inverseBindMatrices" in s:
            s["inverseBindMatrices"] = take(s["inverseBindMatrices"])
    kept = [a for a in g.pop("animations", []) if a["name"].split("|")[-1] in clips]
    for a in kept:
        for s in a["samplers"]:
            s["input"], s["output"] = take(s["input"]), take(s["output"])
    if kept:
        g["animations"] = kept
    for m in g.get("materials", []):  # a name and a flat colour is all that is read
        pbr = m.get("pbrMetallicRoughness", {})
        for t in ("baseColorTexture", "metallicRoughnessTexture"):
            pbr.pop(t, None)
        for t in ("normalTexture", "occlusionTexture", "emissiveTexture", "extensions"):
            m.pop(t, None)
    for k in ("images", "textures", "samplers", "extensionsUsed", "extensionsRequired"):
        g.pop(k, None)
    g.update(accessors=accs, bufferViews=views, buffers=[{"byteLength": len(out)}])
    return bytes(out)


def write(path, g, data):
    path.parent.mkdir(parents=True, exist_ok=True)
    if path.suffix == ".glb":
        text = json.dumps(g, separators=(",", ":")).encode()
        text += b" " * (-len(text) % 4)
        data += b"\0" * (-len(data) % 4)
        path.write_bytes(b"glTF" + struct.pack("<II", 2, 28 + len(text) + len(data)) + struct.pack("<I", len(text)) + b"JSON" + text + struct.pack("<I", len(data)) + b"BIN\0" + data)
    else:
        g["buffers"][0]["uri"] = "data:application/octet-stream;base64," + base64.b64encode(data).decode()
        path.write_text(json.dumps(g, separators=(",", ":")) + "\n")


def main():
    packs = Path(sys.argv[1] if len(sys.argv) > 1 else ROOT / "3dassets")
    to = Path(sys.argv[2] if len(sys.argv) > 2 else ROOT / "3dmodels")
    people = (ROOT / "web/3d/people.js").read_text()
    named = set(re.findall(r"'([A-Za-z0-9_]+)'", "".join(p.read_text() for p in (ROOT / "web/3d").glob("*.js"))))
    clips = {c for line in re.findall(r"const CLIPS = \{.*?\};", people, re.S) for c in re.findall(r"\['(\w+)'", line)}
    worn = set(re.findall(r"\['([mw])', '([A-Z]\w+)'", people)) | {("m", "Casual_2"), ("w", "Casual")}
    jobs = [(f"{RTS}/glTF/{f.name}", (), False) for f in sorted((packs / RTS / "glTF").glob("*.gltf")) if f.stem in named]
    for pack, who in ((MEN, "m"), (WOMEN, "w")):
        for name in sorted(n for w, n in worn if w == who):
            body = (who, name) in {("m", "Casual_2"), ("w", "Casual")}  # only these two move
            jobs.append((f"{pack}/Individual Characters/glTF/{name}.gltf", clips if body else (), False))
    jobs.append((f"{LIB}/Unreal-Godot/UAL2_Standard.glb", clips, True))
    if to.resolve() == packs.resolve():
        sys.exit("that would write over the full packs")
    for name, wanted, bones in jobs:
        g, bins = read(packs / name)
        write(to / name, g, cut(g, bins, wanted, bones))
        raw = (to / name).read_bytes()
        (to / (name + ".gz")).write_bytes(gzip.compress(raw, 9, mtime=0))
    for pack in (RTS, MEN, WOMEN, LIB):
        shutil.copy(packs / pack / "License.txt", to / pack / "License.txt")
    size = lambda what: sum(f.stat().st_size for f in to.rglob(what)) / 1e6
    print(f"{len(jobs)} models in {to}: {size('*.gl*[fb]'):.1f} MB, {size('*.gz'):.1f} MB on the way")


main()
