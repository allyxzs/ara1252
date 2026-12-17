package main

// Trilingual page (EN default, PT, ES).
const Page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1252 — Pricing Dashboard</title>
<style>
*{box-sizing:border-box}:root{--ac:#a3e635;--ac2:#22d3ee;--bg:#0c1405;--mut:#cbbfa8}
body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 10% -10%,#a3e63533,transparent),radial-gradient(820px 520px at 110% 110%,#22d3ee2b,transparent),var(--bg);color:#fff8ec}
.wrap{max-width:1180px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fff8ec;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,var(--ac),var(--ac2));color:#1a1205}
h1{font-size:clamp(30px,5vw,54px);margin:20px 0 4px}.sub{color:var(--mut);max-width:780px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);margin-top:18px}
.gauges{display:flex;flex-wrap:wrap;gap:18px;justify-content:space-around}.gauge{text-align:center;flex:1 1 180px}.dial{width:170px;height:170px;margin:auto;border-radius:50%;display:grid;place-items:center;background:conic-gradient(var(--ac) 0 65%,rgba(255,255,255,.12) 65% 100%);box-shadow:0 0 34px rgba(163,230,53,.35)}.dial b{background:var(--bg);width:122px;height:122px;border-radius:50%;display:grid;place-items:center;font-size:30px}.gauge span{display:block;margin-top:10px;color:var(--mut)}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(190px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;overflow-wrap:anywhere}
.kpi small{color:var(--mut);display:block}.kpi b{font-size:clamp(24px,4vw,38px);color:var(--ac)}
.row{display:flex;flex-wrap:wrap;gap:8px 16px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;overflow-wrap:anywhere}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:rgba(0,0,0,.35);color:#fff8ec;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,var(--ac),var(--ac2));color:#1a1205;cursor:pointer;margin:12px 10px 0 0}
.note{color:var(--mut);font-size:14px;line-height:1.55;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1252</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><div class="hero gauges"><div class="gauge"><div class="dial" id="dial0"><b id="hv0">–</b></div><span data-i18n="hero1"></span></div><div class="gauge"><div class="dial" id="dial1"><b id="hv1">–</b></div><span data-i18n="hero2"></span></div><div class="gauge"><div class="dial" id="dial2"><b id="hv2">–</b></div><span data-i18n="hero3"></span></div></div></section>
<section class="card"><h2 data-i18n="summary"></h2><div class="kpis" id="kpis"></div>
<h2 data-i18n="items"></h2><div id="rows"></div></section>
<section class="card"><h2 data-i18n="input"></h2><textarea id="input"></textarea><br>
<button class="btn" id="run" data-i18n="run"></button><button class="btn" id="demo" data-i18n="demo"></button>
<p id="msg" class="note"></p><p class="note" data-i18n="note"></p></section>
<p class="note" data-i18n="footer"></p></div>
<script>
const I18N={
en:{"title": "Pricing Dashboard", "subtitle": "A lime target panel with price speedometers: current prices against goals, revenue now versus revenue at target, and how many items already hit their mark — local and private.", "hero1": "Goal attainment", "hero2": "Revenue vs target", "hero3": "Items on target", "run": "Run with my data", "demo": "Load demo", "input": "Your data (JSON)", "result": "Result", "summary": "Summary", "items": "Items", "ok": "Updated locally.", "err": "Invalid JSON or values — check the example.", "note": "Honest limits: a local pricing organizer based on numbers you provide. It does not replace a pricing/finance professional, market research or official tax guidance.", "footer": "Local and private · 127.0.0.1 only · no cloud, no telemetry"},
pt:{"title": "Painel de Preços", "subtitle": "Um painel de metas lima com velocímetros de preço: preços atuais contra as metas, receita de hoje contra a receita na meta e quantos itens já bateram o alvo — local e privado.", "hero1": "Atingimento da meta", "hero2": "Receita × meta", "hero3": "Itens na meta", "run": "Executar com meus dados", "demo": "Carregar demo", "input": "Seus dados (JSON)", "result": "Resultado", "summary": "Resumo", "items": "Itens", "ok": "Atualizado localmente.", "err": "JSON ou valores inválidos — confira o exemplo.", "note": "Limites honestos: organizador local de preços a partir dos números que você fornece. Não substitui profissional de precificação/finanças, pesquisa de mercado nem orientação tributária oficial.", "footer": "Local e privado · só 127.0.0.1 · sem nuvem, sem telemetria"},
es:{"title": "Panel de Precios", "subtitle": "Un panel de metas lima con velocímetros de precio: precios actuales contra las metas, ingresos de hoy contra los ingresos en la meta y cuántos artículos ya alcanzaron el objetivo — local y privado.", "hero1": "Cumplimiento de la meta", "hero2": "Ingresos × meta", "hero3": "Artículos en la meta", "run": "Ejecutar con mis datos", "demo": "Cargar demo", "input": "Tus datos (JSON)", "result": "Resultado", "summary": "Resumen", "items": "Artículos", "ok": "Actualizado localmente.", "err": "JSON o valores no válidos — revisa el ejemplo.", "note": "Límites honestos: organizador local de precios a partir de los números que aportas. No sustituye a un profesional de precios/finanzas, investigación de mercado ni orientación tributaria oficial.", "footer": "Local y privado · solo 127.0.0.1 · sin nube, sin telemetría"}};
let lang=localStorage.getItem("ara1252-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function fmt(v){return typeof v==="number"?(Math.round(v*100)/100).toLocaleString(lang==="pt"?"pt-BR":lang):String(v);}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const s=data.summary||{},items=data.items||data.scenarios||[];
 const entries=Object.entries(s);
 document.getElementById("kpis").innerHTML=entries.map(([k,v])=>'<div class="kpi"><small>'+k+'</small><b>'+fmt(v)+'</b></div>').join("");
 entries.slice(0,3).forEach(([k,v],i)=>{const e=document.getElementById("hv"+i); if(e)e.textContent=fmt(v);
   const d=document.getElementById("dial"+i); if(d&&typeof v==="number")d.style.background="conic-gradient(var(--ac) 0 "+Math.max(0,Math.min(100,v))+"%,rgba(255,255,255,.12) "+Math.max(0,Math.min(100,v))+"% 100%)";});
 document.getElementById("rows").innerHTML=items.map(it=>{const name=it.name||it.label||"";
   const rest=Object.entries(it).filter(([k])=>k!=="name"&&k!=="label").map(([k,v])=>k+": "+fmt(v)).join(" · ");
   return '<div class="row"><strong>'+name+'</strong><span>'+rest+'</span></div>';}).join("");
 if(data.tasks)document.getElementById("rows").innerHTML+=data.tasks.map(t=>'<div class="row"><span>'+t+'</span></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1252-lang",lang);apply();});
document.querySelectorAll("[data-slider]").forEach(s=>s.oninput=()=>{document.getElementById("so"+s.dataset.slider).textContent=s.value+"%";});
async function loadDemo(){const r=await fetch("/api/demo"); data=await r.json(); render();}
document.getElementById("demo").onclick=()=>loadDemo();
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/panel",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
document.getElementById("input").value=JSON.stringify({"items": [{"name": "Coffee 500g", "current": 24.9, "target": 27.9, "units": 410}, {"name": "Olive oil", "current": 39.9, "target": 39.9, "units": 180}, {"name": "Granola", "current": 16.5, "target": 19.9, "units": 260}]},null,2);
apply(); loadDemo();
</script></body></html>
`
