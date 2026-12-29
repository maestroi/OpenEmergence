// Map bodies and UI portraits use the same poses. The CC0 sheets are drawn by
// tools/gen_villager_art.py, with one row per look and columns grouped by age.
const villagerArt = (() => {
  const peopleFile = '/art/people-poses.png';
  const columns = 60, posesPerDirection = 5, looksPerAge = 64;
  const down = 0, left = 1, right = 2, up = 3;
  const reduced = matchMedia('(prefers-reduced-motion: reduce)');
  const workRows = {fish:0, plant:1, harvest:1, chop:2, quarry:3, build:4,
    take:5, deliver:5, deposit:5, give:5, carry_water:6};
  const walkPoses = [0, 1, 0, 2];
  const workPoses = [3, 3, 4];
  const carryPoses = [3, 4, 3];
  const gripOffset = [0, -1, 1, 2];
  const frameMs = [240, 180, 170, 190, 160, 200, 200];
  const poses = [];
  let peopleSource, props;

  function look(id) {
    // A permutation of 0–63 gives each village slot its own outfit. Mix both
    // low and high bits so consecutive ids vary across the palette and hats.
    const n = (id * 37 + 19) & 63;
    return n ^ (n >> 3);
  }

  function age(v) {
    return v.is_child ? 1 : v.old ? 2 : 0;
  }

  function texture(source, x, y, w, h) {
    return new PIXI.Texture({source, frame: new PIXI.Rectangle(x, y, w, h)});
  }

  function propTexture(source, column, row) {
    const size = 28;
    const facingLeft = Math.floor(column / 3) === left;
    const load = row >= 5;
    // Leave the transparent half of each tool cell out of the drawn quad.
    // orig keeps the sprite's bottom-centre anchor at the full cell's anchor.
    const x = facingLeft ? (load ? 5 : 0) : (load ? 9 : 14);
    const y = load ? 8 : 4;
    const w = (facingLeft ? 15 : load ? 23 : size) - x;
    const h = (load ? 22 : size) - y;
    return new PIXI.Texture({
      source,
      frame: new PIXI.Rectangle(column * size + x, row * size + y, w, h),
      orig: new PIXI.Rectangle(0, 0, size, size),
      trim: new PIXI.Rectangle(x, y, w, h),
    });
  }

  async function load() {
    const [people, work] = await Promise.all([
      PIXI.Assets.load(peopleFile), PIXI.Assets.load('/art/people-work.png'),
    ]);
    peopleSource = people.source;
    peopleSource.scaleMode = work.source.scaleMode = 'nearest';
    props = Array.from({length: 7}, (_, y) =>
      Array.from({length: 12}, (_, x) => propTexture(work.source, x, y)));
  }

  function portrait(span, v, scale) {
    const w = 16 * scale, h = 24 * scale;
    const grave = v.action === 'grave';
    Object.assign(span.style, {
      width: w + 'px',
      height: h + 'px',
      backgroundImage: grave ? 'url(/art/gravestones.png)' : 'url(' + peopleFile + ')',
      backgroundSize: (grave ? 3 : columns) * w + 'px auto',
      backgroundPosition: -(grave ? v.id % 3 : age(v) * 20) * w + 'px ' +
        (grave ? h - w : -look(v.id) * h) + 'px',
    });
    return span;
  }

  function create(layer, v) {
    const row = look(v.id), band = age(v);
    const key = band * looksPerAge + row;
    const textures = poses[key] ??= Array.from({length: 20}, (_, column) =>
      texture(peopleSource, (band * 20 + column) * 16, row * 24, 16, 24));
    const body = new PIXI.Sprite(textures[0]);
    body.label = v.is_child ? 'child' : 'villager';
    body.anchor.set(.5, 1);
    layer.addChild(body);

    const prop = new PIXI.Sprite(props[0][0]);
    prop.label = 'work-prop';
    prop.anchor.set(.5, 1);
    prop.visible = false;
    layer.addChild(prop);
    return {body, prop, textures, direction: down};
  }

  function animate(figure, v, now, k, dx, dy) {
    if (!figure) return; // a gravestone
    const {body, prop, textures} = figure;
    if (dx || dy) figure.direction = Math.abs(dx) > Math.abs(dy)
      ? (dx > 0 ? right : left) : (dy > 0 ? down : up);
    const walking = k < 1 && (dx || dy);
    let work = Object.hasOwn(workRows, v.action) ? workRows[v.action] : -1;
    if (walking && work < 5) work = v.carry > 0 ? 5 : -1;
    const still = reduced.matches;
    let pose = 0;
    prop.visible = work >= 0;
    if (prop.visible) {
      // The middle frame makes a useful held pose for every kind of work.
      const phase = still ? 1 : Math.floor(now / frameMs[work] + v.id * .71) % 3;
      pose = work < 5 ? workPoses[phase] : carryPoses[phase];
      if (!still && walking) pose = phase === 0 ? 1 : phase === 2 ? 2 : 3;
      // Hands sit just outside the cheek on the wider adult sprites.
      prop.x = !v.is_child && work < 5 ? gripOffset[figure.direction] : 0;
      const frame = props[work][figure.direction * 3 + phase];
      if (prop.texture !== frame) prop.texture = frame;
    } else if (walking && !still) {
      // A stream of new targets can reset the glide before it reaches 1.
      // Keep the stride clock running so both feet step during long walks.
      pose = walkPoses[Math.floor(now / 140 + v.id * .71) % walkPoses.length];
    }
    const frame = textures[figure.direction * posesPerDirection + pose];
    if (body.texture !== frame) body.texture = frame;
  }

  return {load, portrait, create, animate};
})();
