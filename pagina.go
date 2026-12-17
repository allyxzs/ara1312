package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1312 — Museum Archive</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#312e81,transparent),radial-gradient(820px 520px at 112% 112%,#1e1b4b,transparent),#0b0a1f;color:#eef0ff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(165,180,252,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#c7d2fe;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#6366f1,#818cf8);color:#fff;box-shadow:0 0 18px #6366f188}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#b9bcf5;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(165,180,252,.28);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4);margin-top:18px}
.shelf{margin-top:26px;padding:0 10px}
.boxes{display:flex;flex-wrap:wrap;gap:10px;align-items:flex-end;min-height:150px}
.box{flex:1 1 104px;max-width:150px;border-radius:12px 12px 4px 4px;padding:12px 10px 10px;background:linear-gradient(180deg,rgba(129,140,248,.34),rgba(49,46,129,.55));border:1px solid rgba(199,210,254,.55);border-bottom:0;box-shadow:inset 0 1px 0 rgba(255,255,255,.35)}
.box b{display:block;font-size:13px;letter-spacing:.04em;word-break:break-all}
.box span{display:block;font-size:12px;color:#c7d2fe;margin-top:4px;word-break:break-word}
.box .sc{font-size:30px;font-weight:800;color:#fff;margin-top:8px}
.box.good{border-top:6px solid #818cf8}.box.attention{border-top:6px solid #a5b4fc}
.box.risk{border-top:6px solid #f59e0b}.box.critical{border-top:6px solid #f43f5e}
.plank{height:14px;border-radius:4px;background:linear-gradient(90deg,#312e81,#6366f1,#312e81);box-shadow:0 10px 24px rgba(99,102,241,.45)}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(165,180,252,.25);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:32px;display:block;overflow-wrap:anywhere}.kpi span{color:#b9bcf5;font-size:13px;text-transform:uppercase;letter-spacing:.07em}
.row{display:flex;flex-wrap:wrap;gap:8px 14px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.05);margin-top:10px;border-left:6px solid #6366f1}
.row.risk{border-color:#f59e0b}.row.critical{border-color:#f43f5e}.row.attention{border-color:#a5b4fc}
.row small{color:#b9bcf5;overflow-wrap:anywhere}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(165,180,252,.4);background:#100e2a;color:#eef0ff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#6366f1,#818cf8);color:#fff;cursor:pointer;margin-top:12px;box-shadow:0 0 20px #6366f166}
.note{color:#a8abdd;font-size:14px;line-height:1.55;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1312 · 127.0.0.1:13120</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="shelves"></h2><p class="note" data-i18n="shelfHint"></p>
<div class="shelf"><div class="boxes" id="shelf1"></div><div class="plank"></div></div>
<div class="shelf"><div class="boxes" id="shelf2"></div><div class="plank"></div></div></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis">
<div class="kpi"><span data-i18n="records"></span><b id="k-count">–</b></div>
<div class="kpi"><span data-i18n="meanScore"></span><b id="k-score">–</b></div>
<div class="kpi"><span data-i18n="completeness"></span><b id="k-comp">–</b></div>
<div class="kpi"><span data-i18n="duplicates"></span><b id="k-dup">–</b></div>
<div class="kpi"><span data-i18n="missingChecksum"></span><b id="k-check">–</b></div>
<div class="kpi"><span data-i18n="unknownRights"></span><b id="k-rights">–</b></div>
<div class="kpi"><span data-i18n="highRisk"></span><b id="k-risk">–</b></div></div>
<h2 data-i18n="worst"></h2><div id="rows"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="audit"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Museum Archive",subtitle:"A technical-reserve shelf for your catalogue: completeness, duplicate ids, format risk, checksums and rights, scored record by record — local and private.",shelves:"Technical reserve shelves",shelfHint:"Each box is a record; its height is the preservation score and the top band shows the grade.",indicators:"Indicators",records:"Records",meanScore:"Mean score",completeness:"Completeness",duplicates:"Duplicate ids",missingChecksum:"No checksum",unknownRights:"Unknown rights",highRisk:"High format risk",worst:"Records, worst first",try:"Audit your records",tryhint:"Paste JSON like the example ({\"records\":[...]}) and audit locally.",audit:"Audit",limits:"Honest limits: a local metadata audit of what you paste. It is not a backup, does not verify file contents against the checksum, and is not a legal opinion on rights.",good:"good",attention:"attention",risk:"risk",critical:"critical",score:"score",ok:"Audit updated.",err:"Invalid JSON or records.",noIssues:"no issues",i_missing_id:"missing id",i_missing_title:"missing title",i_missing_creator:"missing creator",i_missing_year:"missing year",i_missing_format:"missing format",i_missing_checksum:"missing checksum",i_missing_location:"missing location",i_unknown_rights:"unknown rights",i_duplicate_id:"duplicate id",i_invalid_year:"invalid year",i_weak_checksum:"weak checksum",i_high_format_risk:"high format risk",i_medium_format_risk:"medium format risk",i_unknown_format:"unknown format"},
pt:{title:"Arquivo de Museus",subtitle:"Uma prateleira de reserva técnica para o seu catálogo: completude, ids duplicados, risco de formato, checksums e direitos, com nota por registro — local e privado.",shelves:"Prateleiras da reserva técnica",shelfHint:"Cada caixa é um registro; a altura é a nota de preservação e a faixa do topo mostra o grau.",indicators:"Indicadores",records:"Registros",meanScore:"Nota média",completeness:"Completude",duplicates:"Ids duplicados",missingChecksum:"Sem checksum",unknownRights:"Direitos desconhecidos",highRisk:"Risco alto de formato",worst:"Registros, piores primeiro",try:"Audite seus registros",tryhint:"Cole JSON como o exemplo ({\"records\":[...]}) e audite localmente.",audit:"Auditar",limits:"Limites honestos: auditoria local dos metadados que você cola. Não é backup, não confere o conteúdo dos arquivos com o checksum e não é parecer jurídico sobre direitos.",good:"bom",attention:"atenção",risk:"risco",critical:"crítico",score:"nota",ok:"Auditoria atualizada.",err:"JSON ou registros inválidos.",noIssues:"sem problemas",i_missing_id:"sem id",i_missing_title:"sem título",i_missing_creator:"sem criador",i_missing_year:"sem ano",i_missing_format:"sem formato",i_missing_checksum:"sem checksum",i_missing_location:"sem localização",i_unknown_rights:"direitos desconhecidos",i_duplicate_id:"id duplicado",i_invalid_year:"ano inválido",i_weak_checksum:"checksum fraco",i_high_format_risk:"risco alto de formato",i_medium_format_risk:"risco médio de formato",i_unknown_format:"formato desconhecido"},
es:{title:"Archivo de Museos",subtitle:"Un estante de reserva técnica para tu catálogo: completitud, ids duplicados, riesgo de formato, checksums y derechos, con nota por registro — local y privado.",shelves:"Estantes de la reserva técnica",shelfHint:"Cada caja es un registro; su altura es la nota de preservación y la banda superior muestra el grado.",indicators:"Indicadores",records:"Registros",meanScore:"Nota media",completeness:"Completitud",duplicates:"Ids duplicados",missingChecksum:"Sin checksum",unknownRights:"Derechos desconocidos",highRisk:"Riesgo alto de formato",worst:"Registros, peores primero",try:"Audita tus registros",tryhint:"Pega JSON como el ejemplo ({\"records\":[...]}) y audita localmente.",audit:"Auditar",limits:"Límites honestos: auditoría local de los metadatos que pegas. No es una copia de seguridad, no comprueba el contenido de los archivos con el checksum y no es un dictamen jurídico sobre derechos.",good:"bueno",attention:"atención",risk:"riesgo",critical:"crítico",score:"nota",ok:"Auditoría actualizada.",err:"JSON o registros no válidos.",noIssues:"sin problemas",i_missing_id:"sin id",i_missing_title:"sin título",i_missing_creator:"sin creador",i_missing_year:"sin año",i_missing_format:"sin formato",i_missing_checksum:"sin checksum",i_missing_location:"sin ubicación",i_unknown_rights:"derechos desconocidos",i_duplicate_id:"id duplicado",i_invalid_year:"año inválido",i_weak_checksum:"checksum débil",i_high_format_risk:"riesgo alto de formato",i_medium_format_risk:"riesgo medio de formato",i_unknown_format:"formato desconocido"}};
let lang=localStorage.getItem("ara1312-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
const esc=s=>String(s==null?"":s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function box(r){const t=I18N[lang];const h=86+Math.round(r.score*0.62);
 return '<div class="box '+r.grade+'" style="min-height:'+h+'px"><b>'+esc(r.id||"—")+'</b><span>'+esc(r.format||"—")+' · '+esc(r.location||"—")+'</span><div class="sc">'+r.score+'</div><span>'+t[r.grade]+'</span></div>';}
function render(){const d=data,t=I18N[lang];const half=Math.ceil(d.reports.length/2);
 document.getElementById("shelf1").innerHTML=d.reports.slice(0,half).map(box).join("");
 document.getElementById("shelf2").innerHTML=d.reports.slice(half).map(box).join("");
 document.getElementById("k-count").textContent=d.count;
 document.getElementById("k-score").textContent=d.mean_score;
 document.getElementById("k-comp").textContent=d.mean_completeness+"%";
 document.getElementById("k-dup").textContent=d.duplicate_ids.length?d.duplicate_ids.join(", "):"0";
 document.getElementById("k-check").textContent=d.missing_checksum;
 document.getElementById("k-rights").textContent=d.unknown_rights;
 document.getElementById("k-risk").textContent=d.high_format_risk;
 document.getElementById("rows").innerHTML=d.reports.map(r=>'<div class="row '+r.grade+'"><strong>'+esc(r.id||"—")+' · '+esc(r.title||"—")+'</strong><span>'+t.score+' '+r.score+' · '+t[r.grade]+'</span><small>'+(r.issues.length?r.issues.map(i=>t["i_"+i]||i).join(" · "):t.noIssues)+'</small></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1312-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/audit",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({records:[{id:"MUS-0004",title:"Exhibition walkthrough video",creator:"Museum AV team",year:2004,format:"wmv",checksum:"c8e17a",location:"Reserve B · Shelf 05",rights:"unknown"}]},null,2);
apply();
</script></body></html>`
