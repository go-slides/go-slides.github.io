package playground

// designScript is the preview frame's part of the design mode (design.go). It is
// inert until the page posts {goSlidesDesign: DesignMessage}: then it draws
// handles on the image the person clicked, gives the live feedback of a drag by
// setting that <img>'s inline size (a ghost: the page's text is not touched and
// nothing is asked of the worker during the drag), and on release posts
// {goSlidesGesture:{id,width,height,unit}} to the page, which plans the text
// edit. It makes no network request and evaluates nothing it is sent: the
// message's strings are written with textContent or as attributes, its
// numbers are checked, and it listens to its parent page only. It is one of
// the page's own scripts, by the nonce (the Content Security Policy is the
// preview's, unchanged).
//
// An <img> is known by where it is written: the renderer gives each top-level
// block the class code-line and its source line (data-line), and the DesignMap
// of the render says which image ids the block at (slide, line) holds, in
// order. A block whose image count differs from the map's is not edited.
// An <img> of a slide that holds a locked block (a template made it), found
// in no block of the map, is drawn with a lock badge.
const designScript = `(function(){
var parentWin=window.parent,cfg=null,selID=null,layer=null,drag=null,ghost=null;
var BLUE="#2f81f7";
function box(){return document.getElementById("go-slides-preview")}
function slideOf(el){var b=box();while(el&&el.parentElement!==b)el=el.parentElement;return el?Array.prototype.indexOf.call(b.children,el):-1}
function blockOf(img){var found=null,el=img.parentElement;
while(el&&el!==document.body){if(el.classList&&el.classList.contains("code-line")&&el.tagName.toLowerCase()!=="svg"&&el.hasAttribute("data-line"))found=el;el=el.parentElement}return found}
function idOf(img){if(!cfg||!cfg.map)return null;var s=slideOf(img),b=blockOf(img);if(s<0||!b)return null;var l=+b.getAttribute("data-line");
for(var i=0;i<cfg.map.blocks.length;i++){var k=cfg.map.blocks[i];if(k.slide===s&&k.line===l){var imgs=b.querySelectorAll("img");if(imgs.length!==k.images.length)return null;var n=Array.prototype.indexOf.call(imgs,img);return k.images[n]||null}}return null}
function lockedImg(img){return !!cfg&&!!cfg.map&&(cfg.map.locked||[]).indexOf(slideOf(img))>=0&&idOf(img)===null}
function images(){var b=box();return b?Array.prototype.slice.call(b.querySelectorAll("img")):[]}
function find(id){var l=images();for(var i=0;i<l.length;i++)if(idOf(l[i])===id)return l[i];return null}
function place(d,r){d.style.left=(r.left+window.scrollX)+"px";d.style.top=(r.top+window.scrollY)+"px"}
function el(css,r){var d=document.createElement("div");d.style.cssText="position:absolute;box-sizing:border-box;"+css;if(r){place(d,r);d.style.width=r.width+"px";d.style.height=r.height+"px"}layer.appendChild(d);return d}
function clearLayer(){if(layer){layer.remove();layer=null}}
var DIRS=[["nw",0,0],["n",.5,0],["ne",1,0],["e",1,.5],["se",1,1],["s",.5,1],["sw",0,1],["w",0,.5]];
function draw(){clearLayer();if(!cfg||!cfg.on)return;
layer=document.createElement("div");layer.id="go-slides-design";layer.style.cssText="position:absolute;left:0;top:0;width:0;height:0;z-index:2147483000";document.body.appendChild(layer);
var l=images();for(var i=0;i<l.length;i++){if(lockedImg(l[i])){var r=l[i].getBoundingClientRect();
el("border:2px dashed #8b949e;pointer-events:none",r);
var b=el("pointer-events:auto;background:#8b949e;color:#fff;font:12px/16px sans-serif;padding:0 4px;border-radius:3px;cursor:not-allowed",null);
b.setAttribute("data-locked","true");b.textContent="🔒";b.title=String(cfg.lockTip||"");place(b,r)}}
if(selID===null)return;var img=find(selID);if(!img){selID=null;return}
var s=img.getBoundingClientRect();
el("border:1px solid "+BLUE+";pointer-events:none",s).setAttribute("data-selection",selID);
for(var j=0;j<DIRS.length;j++){(function(d){var h=el("width:10px;height:10px;background:#fff;border:2px solid "+BLUE+";border-radius:2px;pointer-events:auto;touch-action:none;cursor:"+d[0]+"-resize",null);
h.setAttribute("data-handle",d[0]);
h.style.left=(s.left+window.scrollX+d[1]*s.width-5)+"px";h.style.top=(s.top+window.scrollY+d[2]*s.height-5)+"px";
h.addEventListener("pointerdown",function(e){begin(e,d[0],h)})})(DIRS[j])}}
function round(v,u){return u==="%"?Math.round(v*10)/10:Math.round(v)}
function begin(e,dir,h){var img=find(selID);if(!img||e.button!==0)return;e.preventDefault();e.stopPropagation();
var r=img.getBoundingClientRect(),k=img.offsetWidth>0?r.width/img.offsetWidth:1;if(!(k>0))k=1;
var p=img.parentElement;
drag={dir:dir,x:e.clientX,y:e.clientY,w:r.width/k,h:r.height/k,k:k,img:img,style:img.getAttribute("style"),parent:Math.max(1,p?p.offsetWidth:1),nw:null,nh:null,hd:h};
try{h.setPointerCapture(e.pointerId)}catch(x){}
h.addEventListener("pointermove",move);h.addEventListener("pointerup",end);h.addEventListener("pointercancel",abort)}
function move(e){if(!drag)return;var d=drag,dx=(e.clientX-d.x)/d.k,dy=(e.clientY-d.y)/d.k,dir=d.dir,img=d.img;
var sx=dir.indexOf("e")>=0?1:dir.indexOf("w")>=0?-1:0,sy=dir.indexOf("s")>=0?1:dir.indexOf("n")>=0?-1:0;
d.nw=d.nh=null;
if(sx!==0){d.nw=Math.max(8,d.w+sx*dx)}
if(sx===0&&sy!==0){d.nh=Math.max(8,d.h+sy*dy)}
if(d.nw!==null){img.style.width=d.nw+"px";img.style.height="auto"}
if(d.nh!==null){img.style.height=d.nh+"px";img.style.width="auto"}
ghost=d;moveHandles()}
function moveHandles(){if(!layer||!drag)return;var s=drag.img.getBoundingClientRect(),hs=layer.querySelectorAll("[data-handle]");
for(var i=0;i<hs.length;i++)for(var j=0;j<DIRS.length;j++)if(DIRS[j][0]===hs[i].getAttribute("data-handle")){hs[i].style.left=(s.left+window.scrollX+DIRS[j][1]*s.width-5)+"px";hs[i].style.top=(s.top+window.scrollY+DIRS[j][2]*s.height-5)+"px"}
var o=layer.querySelector("[data-selection]");if(o){place(o,s);o.style.width=s.width+"px";o.style.height=s.height+"px"}}
function done(e){if(drag){var h=drag.hd;h.removeEventListener("pointermove",move);h.removeEventListener("pointerup",end);h.removeEventListener("pointercancel",abort);try{h.releasePointerCapture(e.pointerId)}catch(x){}}}
function end(e){if(!drag)return;var d=drag;done(e);drag=null;if(d.nw===null&&d.nh===null)return;
var u=cfg&&cfg.unit==="%"?"%":"px",g={id:selID,unit:u,width:null,height:null};
if(d.nw!==null)g.width=round(u==="%"?d.nw/d.parent*100:d.nw,u);
if(d.nh!==null)g.height=round(u==="%"?d.nh/d.parent*100:d.nh,u);
parentWin.postMessage({goSlidesGesture:g},"*")}
function abort(e){if(!drag)return;var d=drag;done(e);drag=null;restore(d)}
function restore(d){if(!d||!d.img||!d.img.isConnected)return;if(d.style===null)d.img.removeAttribute("style");else d.img.setAttribute("style",d.style)}
document.addEventListener("click",function(e){if(!cfg||!cfg.on||drag)return;var t=e.target;
if(t&&t.closest&&t.closest("#go-slides-design"))return;
var img=t&&t.closest?t.closest("img"):null,id=img?idOf(img):null;
if(selID!==id){selID=id;draw()}},true);
window.addEventListener("resize",function(){if(cfg&&cfg.on)draw()});
window.addEventListener("message",function(e){
if(e.source!==parentWin||!e.data||!e.data.goSlidesDesign)return;
var m=e.data.goSlidesDesign;if(typeof m.on!=="boolean")return;
if(ghost){restore(ghost);ghost=null}
if(m.on){if(m.unit!=="px"&&m.unit!=="%")return;if(m.map&&(typeof m.map.digest!=="string"||!Array.isArray(m.map.blocks)))return}
cfg=m.on?m:null;if(!m.on)selID=null;draw()});
})();`
