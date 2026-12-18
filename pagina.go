package main

// Trilingual page (EN default, PT, ES).
const pageHTML = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1892 — Pilgrimage and Heritage Routes</title><style>
:root{--accent:#d6c48f;--accent2:#a3e635}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,Segoe UI,sans-serif;color:#f4f7fb;background:radial-gradient(900px 500px at 12% -10%,#d6c48f44,transparent),radial-gradient(800px 480px at 95% 110%,#a3e63533,transparent),linear-gradient(160deg,#070b14,#0d1424 60%,#070b14);min-height:100vh}
.wrap{margin:0 auto;padding:26px 18px 40px}
.top{display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between}
.pill{background:#ffffff14;border:1px solid #ffffff2a;border-radius:999px;padding:9px 16px;backdrop-filter:blur(10px);font-weight:700}
.langs{display:flex;gap:6px;flex-wrap:wrap}.langs button{border:1px solid #ffffff33;background:#ffffff12;color:#e8eef7;border-radius:999px;padding:8px 14px;cursor:pointer;font-weight:800}
.langs button.on{background:var(--accent);color:#10131c;border-color:var(--accent)}
h1{font-size:clamp(30px,5vw,52px);margin:20px 0 6px;line-height:1.05}.sub{color:#c3cede;font-size:17px;max-width:760px}
.glass{background:#ffffff10;border:1px solid #ffffff24;border-radius:26px;backdrop-filter:blur(14px);box-shadow:0 18px 50px #0008}
.hero{margin:20px 0;padding:16px}.hero svg{width:100%;height:auto;display:block}
.controls{display:flex;flex-wrap:wrap;gap:18px;align-items:end;padding:18px;margin-bottom:18px}
label{display:grid;gap:7px;color:#c3cede;font-weight:700;font-size:14px}input{accent-color:var(--accent)}
input[type=number]{width:90px;padding:9px;border-radius:12px;border:1px solid #ffffff33;background:#0b1120;color:#fff;font-size:16px}
.big{font-size:clamp(30px,4vw,44px);font-weight:900}.ok{color:#4ade80}.bad{color:#fb7185}
.card{text-align:left;width:100%;color:inherit;cursor:pointer;padding:18px;font:inherit}
.card:hover{border-color:var(--accent)}.card.sel{outline:3px solid var(--accent)}
.card h3{margin:0 0 4px;font-size:20px}.muted{color:#aebdd2}.row{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;align-items:baseline;margin-top:12px}
.badge{background:linear-gradient(90deg,var(--accent),var(--accent2));color:#10131c;border-radius:999px;padding:4px 11px;font-weight:900;font-size:13px}
button.act{background:var(--accent);color:#10131c;border:0;border-radius:999px;padding:11px 18px;font-weight:900;cursor:pointer}
footer{color:#8fa1ba;margin-top:26px;font-size:14px}h2{margin:22px 0 12px}
.wrap{max-width:820px}.grid{display:grid;gap:14px}.card{margin-left:8%}.card:nth-child(even){margin-left:0;margin-right:8%}.hero{text-align:center}
</style></head><body><main class="wrap">
<div class="top"><span class="pill">ARA 1892 · 127.0.0.1:18920</span>
<nav class="langs" aria-label="EN PT ES"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></div>
<h1 id="title"></h1><p class="sub" data-i="subtitle"></p><p class="muted" data-i="demoNote"></p>
<section class="glass hero"><svg viewBox="0 0 640 210" role="img" aria-label="trail stones"><path d="M320 196 C250 150 400 128 322 92 C260 64 340 44 320 8" fill="none" stroke="#d6c48f" stroke-width="5" stroke-dasharray="2 12" stroke-linecap="round"/><ellipse cx="320" cy="188" rx="64" ry="20" fill="#8a7a52" stroke="#fff7" stroke-width="2"/><ellipse cx="300" cy="146" rx="52" ry="17" fill="#a08c5e" stroke="#fff7" stroke-width="2"/><ellipse cx="356" cy="112" rx="44" ry="15" fill="#b3a06e" stroke="#fff7" stroke-width="2"/><ellipse cx="306" cy="76" rx="36" ry="13" fill="#c4b183" stroke="#fff7" stroke-width="2"/><ellipse cx="330" cy="42" rx="28" ry="11" fill="#d6c48f" stroke="#fff7" stroke-width="2"/><ellipse cx="320" cy="14" rx="20" ry="9" fill="#e8dcc0" stroke="#fff7" stroke-width="2"/><path d="M120 190 L210 84 L268 190 Z" fill="#ffffff14"/><path d="M400 190 L492 66 L560 190 Z" fill="#ffffff10"/></svg></section>
<section class="glass controls">
<label><span data-i="budget"></span><input id="budget" type="range" min="100" max="3000" step="50" value="1200"><b id="budgetVal"></b></label>
<label><span data-i="travelers"></span><input id="people" type="number" min="1" max="20" value="2"></label>
<div><div class="muted" data-i="total"></div><div class="big" id="total">—</div><div id="status"></div></div>
<button class="act" id="refresh" data-i="refresh"></button></section>
<h2><span data-i="items"></span> · <span data-i="choose"></span></h2>
<section class="grid" id="cards"></section>
<footer data-i="footer"></footer></main>
<script>
const I18N={"en": {"subtitle": "Heritage trails stone by stone: stages, climbs and nights — mapped on your machine.", "choose": "Choose an option", "budget": "Budget", "travelers": "People", "total": "Total for the group", "perPerson": "lodging", "within": "Within budget", "over": "Over budget", "best": "Best value", "cost": "Cost", "metric": "km", "items": "Trail stages", "refresh": "Reload demo", "footer": "Local only · 127.0.0.1 · no account, no tracking, fictional demo data", "selected": "Selected", "demoNote": "Deterministic offline demo · reference date 2026-12-18", "lang": "Language"}, "pt": {"subtitle": "Trilhas históricas pedra a pedra: etapas, subidas e noites — mapeadas na sua máquina.", "choose": "Escolha uma opção", "budget": "Orçamento", "travelers": "Pessoas", "total": "Total do grupo", "perPerson": "hospedagem", "within": "Dentro do orçamento", "over": "Acima do orçamento", "best": "Melhor custo", "cost": "Custo", "metric": "km", "items": "Etapas da trilha", "refresh": "Recarregar demo", "footer": "Só local · 127.0.0.1 · sem conta, sem rastreio, dados fictícios da demo", "selected": "Selecionado", "demoNote": "Demo offline determinística · data de referência 2026-12-18", "lang": "Idioma"}, "es": {"subtitle": "Senderos históricos piedra a piedra: etapas, subidas y noches — mapeados en tu máquina.", "choose": "Elige una opción", "budget": "Presupuesto", "travelers": "Personas", "total": "Total del grupo", "perPerson": "alojamiento", "within": "Dentro del presupuesto", "over": "Sobre el presupuesto", "best": "Mejor coste", "cost": "Coste", "metric": "km", "items": "Etapas del sendero", "refresh": "Recargar demo", "footer": "Solo local · 127.0.0.1 · sin cuenta, sin rastreo, datos ficticios de la demo", "selected": "Seleccionado", "demoNote": "Demo offline determinista · fecha de referencia 2026-12-18", "lang": "Idioma"}};
const TITLES={en:"ARA 1892 — Pilgrimage and Heritage Routes",pt:"ARA 1892 — Rotas de Peregrinação e Patrimônio",es:"ARA 1892 — Rutas de Peregrinación y Patrimonio"};
let lang=localStorage.getItem("ara1892-lang")||"en"; if(!I18N[lang]) lang="en";
let items=[],sel=0;
const $=id=>document.getElementById(id);
function money(v){return v.toLocaleString(lang==="en"?"en-US":lang==="pt"?"pt-BR":"es-ES",{style:"currency",currency:"USD"})}
function render(){
 const t=I18N[lang]; document.documentElement.lang=lang==="pt"?"pt-BR":lang; document.title=TITLES[lang]; $("title").textContent=TITLES[lang];
 document.querySelectorAll("[data-i]").forEach(el=>el.textContent=t[el.dataset.i]);
 document.querySelectorAll(".langs button").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 const best=items.reduce((m,x,i)=>x.cost<items[m].cost?i:m,0);
 $("cards").innerHTML=items.map((x,i)=>'<button class="glass card'+(i===sel?" sel":"")+'" data-i="'+i+'"><h3>'+x.name+'</h3><div class="muted">'+x.sub+'</div><div class="row"><span class="big">'+money(x.cost)+'</span><span class="muted">'+t.perPerson+'</span></div><div class="row"><span>'+t.metric+": <b>"+x.metric+'</b></span>'+(x.badge?'<span class="badge">'+x.badge+'</span>':"")+(i===best?'<span class="badge">'+t.best+'</span>':"")+(i===sel?'<span class="badge">'+t.selected+'</span>':"")+'</div></button>').join("");
 document.querySelectorAll(".card").forEach(c=>c.onclick=()=>{sel=+c.dataset.i;render()});
 const people=Math.max(1,+$("people").value||1),budget=+$("budget").value;
 $("budgetVal").textContent=money(budget);
 const total=items.length?items[sel].cost*people:0; $("total").textContent=money(total);
 const st=$("status"); st.textContent=total<=budget?t.within:t.over; st.className=total<=budget?"ok":"bad";
}
document.querySelectorAll(".langs button").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1892-lang",lang);render()});
$("budget").oninput=render;$("people").oninput=render;$("refresh").onclick=load;
async function load(){const r=await fetch("/api/demo");const d=await r.json();items=d.items;sel=0;render()}
load();
</script></body></html>`
