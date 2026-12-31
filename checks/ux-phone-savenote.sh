#!/bin/bash
# fix: phone save note (2026-12-24). At 390x844 the save confirmation wrapped
# into a ~64px-wide column starting above the viewport (y=-52) and garbled the
# header row over the Admin/••• buttons. This yardstick drives the real page in
# chrome-headless-shell over CDP at a 390x844 phone viewport, clicks Save, and
# measures the rects: #saved must be inside the header/controls row, on screen,
# and must not overlap any control button. Red before the fix, green after.
set -u
cd "$(dirname "$0")/.." || exit 2
BIN=/tmp/opencode/oe-savenote
WORK=$(mktemp -d /tmp/opencode/savenote.XXXXXX) || exit 2
PORT=$((8900 + RANDOM % 90))
go build -o "$BIN" ./cmd/openemergence || exit 2
( cd "$WORK" && "$BIN" serve --seed 42 --port "$PORT" >"$WORK/serve.log" 2>&1 ) &
SRV=$!
i=0
until curl -sf -o /dev/null "http://localhost:$PORT/api/state" 2>/dev/null; do
  i=$((i+1))
  if [ $i -ge 50 ]; then echo "FAIL: server did not come up"; kill $SRV 2>/dev/null; exit 1; fi
  sleep 0.2
done
cat > "$WORK/driver.js" <<'EOF'
const{spawn}=require("child_process");
const ch=spawn(process.argv[2],["--no-sandbox","--remote-debugging-port="+process.argv[3],"--user-data-dir="+process.argv[4],"about:blank"],{stdio:"ignore"});
const cleanup=()=>{try{ch.kill()}catch{};ch.once("exit",()=>process.exit(0));setTimeout(()=>process.exit(0),3000)};
setTimeout(async()=>{
 try{
  const r=await(await fetch("http://127.0.0.1:"+process.argv[3]+"/json")).json();
  const ws=new WebSocket(r.find(t=>t.type==="page").webSocketDebuggerUrl);
  await new Promise((ok,no)=>{ws.onopen=ok;ws.onerror=no});
  let i=0;const p=new Map();
  const send=(m,q)=>new Promise((ok,no)=>{const k=++i;p.set(k,[ok,no]);ws.send(JSON.stringify({id:k,method:m,params:q||{}}))});
  ws.onmessage=e=>{const m=JSON.parse(e.data);if(p.has(m.id)){const[a,b]=p.get(m.id);p.delete(m.id);m.error?b(m.error):a(m.result)}};
  await send("Page.enable");
  await send("Emulation.setDeviceMetricsOverride",{width:390,height:844,deviceScaleFactor:2,mobile:true});
  await send("Page.navigate",{url:process.argv[5]});
  await new Promise(x=>setTimeout(x,4000));
  await send("Runtime.evaluate",{expression:'document.getElementById("save").click()'});
  await new Promise(x=>setTimeout(x,1500));
  const expr='(()=>{const R=e=>{const r=e.getBoundingClientRect();return{x:r.x,y:r.y,w:r.width,h:r.height}};'+
   'const s=document.getElementById("saved");'+
   'return JSON.stringify({cw:document.documentElement.clientWidth,txt:(s.innerText||"").trim(),'+
   'saved:R(s),header:R(document.querySelector("header")),'+
   'admin:R(document.getElementById("adminToggle")),more:R(document.querySelector("#more summary")),'+
   'inspect:R(document.getElementById("inspect")),pause:R(document.getElementById("pause")),'+
   'speed:R(document.getElementById("speed")),camera:R(document.getElementById("camera"))});})()';
  const v=await send("Runtime.evaluate",{expression:expr,returnByValue:true});
  const m=JSON.parse(v.result.value);m.fit={};
  for(const w of[390,375,360,320]){ // the whole header fits on smaller phones too, and no button covers the clock
   await send("Emulation.setDeviceMetricsOverride",{width:w,height:740,deviceScaleFactor:2,mobile:true});
   await new Promise(x=>setTimeout(x,400));
   const o=await send("Runtime.evaluate",{returnByValue:true,expression:'(()=>{const R=e=>e.getBoundingClientRect(),c=R(document.getElementById("clock")),bad=[];'+
    'for(const e of document.querySelectorAll("header button,header select")){const r=R(e);if(!r.width||e.closest("#more:not([open])"))continue;'+
    'if(r.left< -0.5||r.right>'+w+'.5)bad.push(e.id+" off the screen");'+
    'if(c.left<r.right-0.5&&r.left<c.right-0.5&&c.top<r.bottom-0.5&&r.top<c.bottom-0.5)bad.push(e.id+" over the clock")}return bad.join(", ")})()'});
   m.fit[w]=o.result.value}
  console.log(JSON.stringify(m));
  cleanup();
 }catch(e){console.error(e);cleanup()}
},1500);
EOF
cat > "$WORK/assert.js" <<'EOF'
let s="";process.stdin.on("data",d=>s+=d).on("end",()=>{
 const m=JSON.parse(s);
 const R=m.saved,H=m.header,f=[];
 const ov=(a,b)=>a.x<b.x+b.w&&b.x<a.x+a.w&&a.y<b.y+b.h&&b.y<a.y+a.h;
 console.log(`saved x${m.saved.x.toFixed(0)} y${m.saved.y.toFixed(0)} w${m.saved.w.toFixed(0)} h${m.saved.h.toFixed(0)} txt=${JSON.stringify(m.txt)}`);
 console.log(`header y${H.y.toFixed(0)} h${H.h.toFixed(0)} viewportW=${m.cw}`);
 if(m.cw!==390)f.push(`phone emulation quirk: layout viewport ${m.cw}, want 390`);
 if(!m.txt.includes("saved"))f.push(`#saved shows no confirmation: ${JSON.stringify(m.txt)}`);
 if(m.saved.w<=2)f.push(`#saved invisible (w=${m.saved.w})`);
 if(m.saved.y< -0.5||m.saved.y+m.saved.h>844.5||m.saved.x< -0.5||m.saved.x+m.saved.w>390.5)f.push(`#saved leaves the 390x844 viewport`);
 if(m.saved.y<H.y-0.5||m.saved.y+m.saved.h>H.y+H.h+0.5||m.saved.x<H.x-0.5||m.saved.x+m.saved.w>H.x+H.w+0.5)f.push(`#saved escapes the header/controls row`);
 for(const[n,b]of[["#adminToggle",m.admin],["#more summary",m.more],["#inspect",m.inspect],["#pause",m.pause],["#speed",m.speed],["#camera",m.camera]])
  if(ov(m.saved,b))f.push(`#saved overlaps ${n}`);
 for(const w in m.fit)if(m.fit[w])f.push(`${w} wide: ${m.fit[w]}`);
 if(f.length){for(const x of f)console.log("FAIL: "+x);process.exit(1)}
 console.log("PASS: #saved inside the header row, on screen, no control overlap");
});
EOF
NODE=$(command -v node) || NODE="$HOME/.local/bin/node"
JSON=$("$NODE" "$WORK/driver.js" "$HOME/.local/bin/chrome-headless-shell" $((PORT+1000)) "$WORK/profile" "http://localhost:$PORT/" 2>"$WORK/driver.err")
DRIVER_RC=$?
kill $SRV 2>/dev/null
wait $SRV 2>/dev/null
if [ $DRIVER_RC -ne 0 ]; then
  echo "FAIL: driver failed: $(tail -3 "$WORK/driver.err")"
  rm -rf "$WORK"
  exit 1
fi
printf '%s' "$JSON" | "$NODE" "$WORK/assert.js"
RC=$?
rm -rf "$WORK"
exit $RC
