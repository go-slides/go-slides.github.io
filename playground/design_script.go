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
// The page writes, before it, var gsToken: the document's own nonce, which no
// other document can know. Every gesture carries it and the page refuses one
// that does not match the document it rendered, so a page the frame navigated
// to (the frame's WindowProxy outlives a navigation) cannot forge a resize; the
// overlay's own elements are named by it too (a deck's markup cannot collide
// with them); and clicks on links are cancelled, so the frame is not navigated
// by the deck at all.
//
// An <img> is known by its name, not by where it is: the worker writes
// data-gs="<key>-<id>" on each image it can account for (tagImages), the key
// being the DesignMap's, and the overlay selects an <img> carrying that and
// nothing else. A raw <img>, an emoji or a video's poster has none: it is not
// selectable. A drag writes the one size it moves, unless the image has the
// other in the deck too: then both, in the proportions shown, so that the text
// says what the preview showed. A drag that ends where it began writes nothing.
// An <img> of a slide that holds a locked block (a template made it), found
// in no block of the map, is drawn with a lock badge.
const designScript = `(function(){
var parentWin=window.parent,cfg=null,selID=null,layer=null,drag=null,ghost=null;
var BLUE="#2f81f7";
function box(){return document.getElementById("go-slides-preview")}
function slideOf(el){var b=box();while(el&&el.parentElement!==b)el=el.parentElement;return el?Array.prototype.indexOf.call(b.children,el):-1}
function ids(){var o={};if(cfg&&cfg.map&&Array.isArray(cfg.map.blocks))for(var i=0;i<cfg.map.blocks.length;i++){var im=cfg.map.blocks[i].images||[];for(var j=0;j<im.length;j++)if(typeof im[j]==="string")o[im[j]]=true}return o}
function idOf(img){if(!cfg||!cfg.map||typeof cfg.map.key!=="string"||cfg.map.key==="")return null;var a=img.getAttribute("data-gs"),p=cfg.map.key+"-";
if(a===null||a.slice(0,p.length)!==p)return null;var id=a.slice(p.length);return Object.prototype.hasOwnProperty.call(ids(),id)?id:null}
function has(list,id){return Array.isArray(list)&&list.indexOf(id)>=0}
function lockedImg(img){return !!cfg&&!!cfg.map&&(cfg.map.locked||[]).indexOf(slideOf(img))>=0&&idOf(img)===null}
function images(){var b=box();return b?Array.prototype.slice.call(b.querySelectorAll("img")):[]}
function find(id){var l=images();for(var i=0;i<l.length;i++)if(idOf(l[i])===id)return l[i];return null}
function place(d,r){d.style.left=(r.left+window.scrollX)+"px";d.style.top=(r.top+window.scrollY)+"px"}
function el(css,r){var d=document.createElement("div");d.style.cssText="position:absolute;box-sizing:border-box;"+css;if(r){place(d,r);d.style.width=r.width+"px";d.style.height=r.height+"px"}layer.appendChild(d);return d}
function clearLayer(){if(layer){layer.remove();layer=null}}
var DIRS=[["nw",0,0],["n",.5,0],["ne",1,0],["e",1,.5],["se",1,1],["s",.5,1],["sw",0,1],["w",0,.5]];
function draw(){clearLayer();if(!cfg||!cfg.on)return;
layer=document.createElement("div");layer.id="gs-"+gsToken;layer.style.cssText="position:absolute;left:0;top:0;width:0;height:0;z-index:2147483000";document.body.appendChild(layer);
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
function begin(e,dir,h){var img=find(selID);if(!img||e.button!==0)return;e.preventDefault();e.stopPropagation();
var r=img.getBoundingClientRect(),k=img.offsetWidth>0?r.width/img.offsetWidth:1;if(!(k>0))k=1;
var p=img.parentElement;
drag={dir:dir,x:e.clientX,y:e.clientY,w:r.width/k,h:r.height/k,k:k,img:img,style:img.getAttribute("style"),parent:Math.max(1,p?p.offsetWidth:1),nw:null,nh:null,hd:h,id:selID};
try{h.setPointerCapture(e.pointerId)}catch(x){}
h.addEventListener("pointermove",move);h.addEventListener("pointerup",end);h.addEventListener("pointercancel",abort)}
function move(e){if(!drag)return;var d=drag,dx=(e.clientX-d.x)/d.k,dy=(e.clientY-d.y)/d.k,dir=d.dir,img=d.img;
var sx=dir.indexOf("e")>=0?1:dir.indexOf("w")>=0?-1:0,sy=dir.indexOf("s")>=0?1:dir.indexOf("n")>=0?-1:0;
d.nw=d.nh=null;
if(sx!==0){d.nw=Math.max(8,d.w+sx*dx)}
if(sx===0&&sy!==0){d.nh=Math.max(8,d.h+sy*dy)}
var both=cfg&&cfg.map&&d.h>0&&d.w>0;
if(d.nw!==null){if(both&&has(cfg.map.hasH,d.id)){d.nh=d.nw*d.h/d.w;img.style.width=d.nw+"px";img.style.height=d.nh+"px"}else{img.style.width=d.nw+"px";img.style.height="auto"}}
if(d.nh!==null&&d.nw===null){if(both&&has(cfg.map.hasW,d.id)){d.nw=d.nh*d.w/d.h;img.style.height=d.nh+"px";img.style.width=d.nw+"px"}else{img.style.height=d.nh+"px";img.style.width="auto"}}
ghost=d;moveHandles()}
function moveHandles(){if(!layer||!drag)return;var s=drag.img.getBoundingClientRect(),hs=layer.querySelectorAll("[data-handle]");
for(var i=0;i<hs.length;i++)for(var j=0;j<DIRS.length;j++)if(DIRS[j][0]===hs[i].getAttribute("data-handle")){hs[i].style.left=(s.left+window.scrollX+DIRS[j][1]*s.width-5)+"px";hs[i].style.top=(s.top+window.scrollY+DIRS[j][2]*s.height-5)+"px"}
var o=layer.querySelector("[data-selection]");if(o){place(o,s);o.style.width=s.width+"px";o.style.height=s.height+"px"}}
function done(e){if(drag){var h=drag.hd;h.removeEventListener("pointermove",move);h.removeEventListener("pointerup",end);h.removeEventListener("pointercancel",abort);try{h.releasePointerCapture(e.pointerId)}catch(x){}}}
function end(e){if(!drag)return;var d=drag;done(e);drag=null;if(d.nw===null&&d.nh===null)return;
var g={token:gsToken,id:d.id,unit:"px",width:null,height:null};
if(d.nw!==null)g.width=Math.round(d.nw);
if(d.nh!==null)g.height=Math.round(d.nh);
if((g.width===null||g.width===Math.round(d.w))&&(g.height===null||g.height===Math.round(d.h))){restore(d);ghost=null;return}
parentWin.postMessage({goSlidesGesture:g},"*")}
function abort(e){if(!drag)return;var d=drag;done(e);drag=null;restore(d)}
function restore(d){if(!d||!d.img||!d.img.isConnected)return;if(d.style===null)d.img.removeAttribute("style");else d.img.setAttribute("style",d.style)}
document.addEventListener("click",function(e){if(!cfg||!cfg.on||drag)return;var t=e.target;
if(t&&t.closest&&t.closest("#gs-"+gsToken))return;
var img=t&&t.closest?t.closest("img"):null,id=img?idOf(img):null;
if(selID!==id){selID=id;draw()}},true);
function noNav(e){var t=e.target,a=t&&t.closest?t.closest("a[href],area[href]"):null;if(a)e.preventDefault()}
document.addEventListener("click",noNav,true);document.addEventListener("auxclick",noNav,true);
window.addEventListener("resize",function(){if(cfg&&cfg.on)draw()});
window.addEventListener("message",function(e){
if(e.source!==parentWin||!e.data||!e.data.goSlidesDesign)return;
var m=e.data.goSlidesDesign;if(typeof m.on!=="boolean")return;
if(ghost){restore(ghost);ghost=null}
if(m.on){if(m.map&&(typeof m.map.digest!=="string"||!Array.isArray(m.map.blocks)))return}
cfg=m.on?m:null;if(!m.on)selID=null;draw()});
})();`
