// The current map can boot independently of the next village's artwork.
Object.defineProperty(art, 'ready', {value: loadAtlas()});

async function loadAtlas() {
  const response = await fetch('/art/atlas.json');
  if (!response.ok) throw new Error('Cannot load village atlas');
  const frames = await response.json();
  const sources = new Map();
  await Promise.all([...new Set(Object.values(frames).map(f => f.sheet))].map(async file => {
    const {source} = await PIXI.Assets.load('/art/' + file);
    source.scaleMode = 'nearest';
    sources.set(file, source);
  }));
  const textures = new Map();
  for (const [name, {sheet,x,y,w,h}] of Object.entries(frames)) {
    textures.set(name, new PIXI.Texture({
      source: sources.get(sheet), frame: new PIXI.Rectangle(x,y,w,h)
    }));
  }
  // Keep the manifest enumerable only over regular grid sheets.
  Object.defineProperty(art, 'sprite', {value(name) {
    if (!textures.has(name)) throw new RangeError('Unknown sprite: ' + name);
    return new PIXI.Sprite(textures.get(name));
  }});
}

// Winter and autumn (the rule years) turn the greens of the same art into snow,
// dry grass and yellow leaves, by how light they are. The sheets keep the turned
// frames under the name of the season; spring and summer have none.
const TURN = {
  winter: l => [150+l*.5, 165+l*.45, 180+l*.4],
  autumn: (l, leaves) => leaves ? [40+l*1.15, l*.95, l*.35] : [30+l*.95, 25+l*.82, 5+l*.42],
};
Object.defineProperty(art, 'dress', {value(season) {
  if (!TURN[season] || art.meadow[season]) return;
  for (const name of ['meadow','grove','edges','details','shrubs','crops','roots']) {
    const sheet = art[name], {source} = sheet.frames[0];
    const canvas = document.createElement('canvas');
    canvas.width = source.width;
    canvas.height = source.height;
    const c = canvas.getContext('2d');
    c.drawImage(source.resource, 0, 0);
    const image = c.getImageData(0, 0, canvas.width, canvas.height), d = image.data;
    for (let i=0; i<d.length; i+=4) {
      const [r,g,b] = d.subarray(i, i+3);
      if (g > r*.9 && g > b*1.05) d.set(TURN[season]((r+2*g+b)/4, name === 'grove' || name === 'shrubs'), i);
    }
    c.putImageData(image, 0, 0);
    const turned = PIXI.Texture.from(canvas).source;
    turned.scaleMode = 'nearest';
    sheet[season] = sheet.frames.map(f => new PIXI.Texture({source: turned, frame: f.frame}));
  }
}});
