package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1384 — Cultural Genealogy Atelier</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;background:radial-gradient(900px 520px at 12% -10%,#5a2230,transparent),radial-gradient(820px 520px at 112% 112%,#4a1e2b,transparent),#170b10;color:#ffe9e2}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,233,226,.08);border:1px solid rgba(255,180,158,.28);border-radius:999px;padding:6px;backdrop-filter:blur(12px);font-family:system-ui,sans-serif}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#ffd9cf;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#ff6f61,#ff9e7d);color:#33101a}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px;font-style:italic}.sub{color:#e8b3a6;max-width:740px;line-height:1.55;font-family:system-ui,sans-serif}
.table{margin-top:22px;border-radius:30px;padding:26px;background:linear-gradient(160deg,rgba(255,111,97,.16),rgba(255,255,255,.05));border:1px solid rgba(255,180,158,.3);box-shadow:0 30px 70px rgba(0,0,0,.45);backdrop-filter:blur(14px)}
.album{display:flex;flex-wrap:wrap;gap:18px;justify-content:center;padding:8px 0 4px}
.polaroid{background:#fff4ec;color:#4a2430;width:196px;padding:12px 12px 16px;border-radius:6px;box-shadow:0 16px 34px rgba(0,0,0,.4);text-align:center}
.polaroid:nth-child(odd){transform:rotate(-2.4deg)}.polaroid:nth-child(even){transform:rotate(2deg)}
.polaroid .photo{height:118px;border-radius:4px;background:radial-gradient(circle at 50% 34%,#ffd9cf 0 26px,transparent 27px),linear-gradient(160deg,#ff9e7d,#c94f5e);display:flex;align-items:flex-end;justify-content:center}
.polaroid .photo b{font-size:44px;color:#fff4ec;text-shadow:0 2px 10px rgba(0,0,0,.35);line-height:1;padding-bottom:8px}
.polaroid p{margin:10px 0 2px;font-style:italic}.polaroid small{color:#9a5a63;font-family:system-ui,sans-serif}
.bar{height:8px;border-radius:99px;background:#f3d5c8;margin-top:10px;overflow:hidden}.bar i{display:block;height:100%;background:linear-gradient(90deg,#ff6f61,#ffb59e)}
.grid{display:grid;grid-template-columns:1fr 1fr;gap:18px;margin-top:18px}@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,233,226,.07);border:1px solid rgba(255,180,158,.22);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35)}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px;margin-top:18px}
.kpi{background:rgba(255,233,226,.07);border:1px solid rgba(255,180,158,.2);border-radius:20px;padding:16px;font-family:system-ui,sans-serif}
.kpi b{font-size:32px;display:block;color:#ffb59e}.kpi span{color:#e8b3a6;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.thread{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;align-items:center;padding:11px 14px;border-radius:16px;background:rgba(255,233,226,.06);margin-top:9px;font-family:system-ui,sans-serif;border-left:6px solid #ff6f61}
.thread.risk{border-color:#ffd166}.thread em{color:#e8b3a6;font-style:normal;font-size:14px}
.idea{padding:14px 16px;border-radius:18px;background:rgba(255,233,226,.06);margin-top:10px;font-family:system-ui,sans-serif}
.idea .tag{display:inline-block;border-radius:999px;padding:3px 12px;background:linear-gradient(90deg,#ff6f61,#ff9e7d);color:#33101a;font-weight:800;font-size:12px;text-transform:uppercase;letter-spacing:.06em}
.idea p{margin:8px 0 2px}.idea small{color:#e8b3a6}
.gap{font-family:system-ui,sans-serif;color:#ffd9cf;padding:7px 0;border-bottom:1px dashed rgba(255,180,158,.3)}
textarea{width:100%;min-height:140px;border-radius:16px;border:1px solid rgba(255,180,158,.35);background:#200d14;color:#ffe9e2;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#ff6f61,#ff9e7d);color:#33101a;cursor:pointer;margin-top:12px;font-family:system-ui,sans-serif}
.note{color:#d99c8e;font-size:14px;line-height:1.55;margin-top:18px;font-family:system-ui,sans-serif}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1384</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="table"><h2 data-i18n="table"></h2><p class="note" id="family"></p><div class="album" id="album"></div>
<div class="kpis">
<div class="kpi"><span data-i18n="richness"></span><b id="k-rich">–</b></div>
<div class="kpi"><span data-i18n="people"></span><b id="k-people">–</b></div>
<div class="kpi"><span data-i18n="span"></span><b id="k-span">–</b></div>
<div class="kpi"><span data-i18n="places"></span><b id="k-places">–</b></div></div></section>
<div class="grid">
<section class="card"><h2 data-i18n="threads"></h2><div id="threads"></div>
<h2 data-i18n="gaps"></h2><div id="gaps"></div></section>
<section class="card"><h2 data-i18n="ideas"></h2><div id="ideas"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="create"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Cultural Genealogy Atelier",subtitle:"Spread the family album on the memory table: ancestors, traditions, artifacts and stories become concrete cultural projects — local and private.",table:"The memory table, generation by generation",richness:"Richness /100",people:"People",span:"Year span",places:"Places",threads:"Cultural threads",carriers:"carriers",gen:"generations",atrisk:"at risk",ideas:"Projects to create",gaps:"Gaps to fill",try:"Create from your family",tryhint:"Paste JSON like the example ({\"family\":\"...\",\"people\":[...]}) and create locally.",create:"Create projects",limits:"Honest limits: a local atelier over data you provide. It does not verify ancestry or replace archives, registries or professional genealogists; treat scores as creative prompts, not proof.",album:"album",map:"map",audio:"audio",rescue:"rescue",exhibition:"exhibition",score:"score",complete:"of the generation recorded",ok:"Projects updated.",err:"Invalid JSON or people."},
pt:{title:"Ateliê de Genealogia Cultural",subtitle:"Espalhe o álbum da família sobre a mesa de memória: ancestrais, tradições, objetos e histórias viram projetos culturais concretos — local e privado.",table:"A mesa de memória, geração por geração",richness:"Riqueza /100",people:"Pessoas",span:"Anos de história",places:"Lugares",threads:"Fios culturais",carriers:"portadores",gen:"gerações",atrisk:"em risco",ideas:"Projetos para criar",gaps:"Lacunas para preencher",try:"Crie a partir da sua família",tryhint:"Cole JSON como o exemplo ({\"family\":\"...\",\"people\":[...]}) e crie localmente.",create:"Criar projetos",limits:"Limites honestos: ateliê local sobre dados que você fornece. Não comprova ancestralidade nem substitui arquivos, cartórios ou genealogistas profissionais; trate os placares como convites criativos, não prova.",album:"álbum",map:"mapa",audio:"áudio",rescue:"resgate",exhibition:"exposição",score:"placar",complete:"da geração registrada",ok:"Projetos atualizados.",err:"JSON ou pessoas inválidas."},
es:{title:"Taller de Genealogía Cultural",subtitle:"Extiende el álbum familiar sobre la mesa de la memoria: ancestros, tradiciones, objetos e historias se convierten en proyectos culturales concretos — local y privado.",table:"La mesa de la memoria, generación por generación",richness:"Riqueza /100",people:"Personas",span:"Años de historia",places:"Lugares",threads:"Hilos culturales",carriers:"portadores",gen:"generaciones",atrisk:"en riesgo",ideas:"Proyectos para crear",gaps:"Vacíos por completar",try:"Crea desde tu familia",tryhint:"Pega JSON como el ejemplo ({\"family\":\"...\",\"people\":[...]}) y crea localmente.",create:"Crear proyectos",limits:"Límites honestos: taller local sobre datos que aportas. No comprueba la ascendencia ni sustituye archivos, registros o genealogistas profesionales; trata los puntajes como invitaciones creativas, no como prueba.",album:"álbum",map:"mapa",audio:"audio",rescue:"rescate",exhibition:"exposición",score:"puntaje",complete:"de la generación registrada",ok:"Proyectos actualizados.",err:"JSON o personas no válidos."}};
let lang=localStorage.getItem("ara1384-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("family").textContent=d.family+" · "+d.oldest+" → "+d.year_span;
 document.getElementById("k-rich").textContent=d.richness;
 document.getElementById("k-people").textContent=d.people;
 document.getElementById("k-span").textContent=d.year_span;
 document.getElementById("k-places").textContent=d.places.length;
 document.getElementById("album").innerHTML=d.by_generation.map(g=>'<div class="polaroid"><div class="photo"><b>'+g.people+'/'+g.expected+'</b></div><p>'+t.gen+' '+g.generation+'</p><small>'+Math.round(g.completeness*100)+'% '+t.complete+'</small><div class="bar"><i style="width:'+(g.completeness*100)+'%"></i></div></div>').join("");
 document.getElementById("threads").innerHTML=d.threads.map(x=>'<div class="thread'+(x.at_risk?' risk':'')+'"><strong>'+x.tradition+'</strong><em>'+x.carriers+' '+t.carriers+' · '+x.generations+' '+t.gen+(x.at_risk?' · '+t.atrisk:'')+'</em></div>').join("");
 document.getElementById("gaps").innerHTML=d.gaps.map(g=>'<div class="gap">'+g+'</div>').join("");
 document.getElementById("ideas").innerHTML=d.ideas.map(i=>'<div class="idea"><span class="tag">'+t[i.kind]+' · '+t.score+' '+i.score+'</span><p><strong>'+i.title+'</strong></p><small>'+i.basis+'</small></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1384-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/create",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({family:"Almeida-Ribeiro",people:[{name:"Marina Almeida",generation:0,birth_year:1992,place:"Recife",traditions:["bordado"],artifacts:["caderno de receitas"],stories:6},{name:"Rosa Almeida",generation:2,birth_year:1938,place:"Caruaru",traditions:["bordado","cantigas"],artifacts:["panela de barro"],stories:12}]},null,2);
apply();
</script></body></html>`
