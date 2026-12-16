// Compile Auto Layout into shared, content-addressed widget descriptions.
// Usage: node tool/bridge.cjs <extracted directory> <comparison directory>
const fs=require('node:fs'),path=require('node:path');
const [src,out]=process.argv.slice(2);
const read=name=>JSON.parse(fs.readFileSync(path.join(src,name+'.json'),'utf8'));
const design=read('design'),layout=read('layout').nodes,manifest=read('manifest');
const proto=new Map(read('prototype').nodes.map(n=>[n.id,n.reactions?.[0]?.action]));
const screens=design.roots.slice(0,4).flatMap(r=>r.rest.document.children.filter(n=>n.absoluteBoundingBox.height===852));
if(screens.length!==35||design.source.pageId!=='12:9908')throw Error('Incorrect export');
const nodes=[],styles=[],icons=[],refs=[];
const intern=(arr,obj)=>{const s=JSON.stringify(obj);let i=arr.indexOf(s);if(i<0){i=arr.length;arr.push(s)}return i};
function paint(list){
 const p=list?.find(p=>p.visible!==false);
 if(!p?.color)return;
 const {r,g,b,a}=p.color;
 return [a*(p.opacity??1),r,g,b].reduce((v,x)=>v*256+Math.round(x*255),0);
}
function icon(n){
 const box=n.absoluteBoundingBox;
 let svg='<svg fill="none" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 '+box.width+' '+box.height+'">';
 function add(c){
  const file=design.assets.vectors[c.id];
  if(!file)return c.children?.forEach(add);
  const b=c.absoluteRenderBounds||c.absoluteBoundingBox;
  const raw=fs.readFileSync(path.join(src,file.path),'utf8');
  // Preserve subpixel offsets between independently exported Rune paths.
  // Rune wifi-low is bottom-aligned in the signal family. In the
  // standalone offline badge center its visible bounds, preserving its paths.
  const x=Number((b.x-box.x).toFixed(4));
  const dy=n.name==='Rune / Outline / wifiOff / offline' ? (box.height-b.height)/2 : b.y-box.y;
  const y=Number(dy.toFixed(4));
  // The land component embeds a 22-unit master in a 23-unit frame.
  const scale=n.name==='Rune / Outline / land / land' && box.width===23 &&
    Math.abs(b.width-18.3333)<0.01 ? 'scale(1.0454545455) ' : '';
  svg+='<g transform="'+scale+'translate('+x+' '+y+')">'+raw.slice(raw.indexOf('>')+1,raw.lastIndexOf('</svg>')).replace(/ id="[^"]+"/g,'')+'</g>';
 }
 add(n);
 const i=intern(icons,svg+'</svg>');
 return 'assets/icons/'+i+'.svg';
}
function compile(n){
 const {width:w,height:h}=layout[n.id].geometry;
 const text=n.type==='TEXT',vector=n.name.startsWith('Rune /')||design.assets.vectors[n.id];
 const target=screens.findIndex(f=>f.id===proto.get(n.id)?.destinationId);
 const style=n.style;
 const o={name:text?'text':n.name, text:n.characters==='Создайте аккаунт'?'Создайте\nаккаунт':n.characters, to:target<0?undefined:target,
  fill:n.layoutSizingHorizontal==='FILL'||undefined,
  w:n.layoutSizingHorizontal==='FIXED'||vector?w:undefined,
  h:n.layoutSizingVertical==='FIXED'||(text&&n.layoutSizingVertical==='FILL')||vector||(!text&&!n.children?.length)?h:n.minHeight||undefined,
  color:vector?undefined:paint(n.fills), border:paint(n.strokes), radius:n.cornerRadius||undefined,
  stroke:paint(n.strokes)?n.strokeWeight:undefined,
  row:n.layoutMode==='HORIZONTAL'||undefined, gap:n.itemSpacing||undefined,
  main:n.primaryAxisAlignItems,cross:n.counterAxisAlignItems,
  pad:[n.paddingLeft,n.paddingTop,n.paddingRight,n.paddingBottom].map(v=>v||0)};
 if(!o.pad.some(Boolean))delete o.pad;
 if(vector)o.icon=icon(n);
 else if(text)o.style=intern(styles,[style.fontSize,style.fontWeight,style.lineHeightPx,style.letterSpacing,style.textAlignHorizontal]);
 else if(n.children?.length)o.children=n.children.map(compile);
 return intern(nodes,o);
}
const roots=screens.map((n,i)=>{
 const r=manifest.roots.find(r=>r.id===layout[n.id].parentId);
 const b=layout[n.id].geometry;
 refs.push({i,name:n.name,png:path.join(src,r.preview),x:b.x,y:b.y,scale:r.previewScale||1});
 return compile(n);
});
fs.mkdirSync(out,{recursive:true});
fs.writeFileSync(path.join(out,'refs.json'),JSON.stringify(refs));
icons.forEach((s,i)=>fs.writeFileSync('assets/icons/'+i+'.svg',JSON.parse(s).replace('<svg ', '<svg data-export="Torga: Figma layers recomposed; Rune Icons Apache-2.0 where applicable" ')));
fs.writeFileSync('assets/design.json',JSON.stringify({roots,styles:styles.map(JSON.parse),nodes:nodes.map(JSON.parse)},null,1));
console.log(nodes.length,'nodes',styles.length,'styles',icons.length,'icons');
