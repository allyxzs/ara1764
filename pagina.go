package main

// pagina.go — trilingual page (EN default, PT, ES) for ARA 1764.
const PAGE = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1764 — Archery Score Lab</title>
<style>
*{box-sizing:border-box}:root{--accent:#a78bfa}
body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,#a78bfa33,transparent 60%),linear-gradient(160deg,#070b13,#0b101c 55%,#070b13);color:#eef2f8;min-height:100vh}
.wrap{max-width:1140px;margin:0 auto;padding:28px 18px 48px}
header{display:flex;flex-wrap:wrap;gap:16px;align-items:flex-start;justify-content:space-between}
.badge{color:var(--accent);font-weight:900;letter-spacing:.22em}
h1{font-size:clamp(28px,5vw,46px);margin:4px 0;line-height:1.05}h2{margin:0 0 14px;font-size:20px}
.sub{color:#9fb0c3;max-width:660px;line-height:1.5}
.langs{display:flex;gap:6px;background:rgba(255,255,255,.06);padding:5px;border-radius:999px;border:1px solid rgba(255,255,255,.1)}
.langs button{border:0;background:transparent;color:#eef2f8;padding:8px 16px;border-radius:999px;cursor:pointer;font-weight:800}
.langs button.on{background:var(--accent);color:#08101c}
.grid{display:grid;gap:18px;margin-top:20px;grid-template-columns:1fr 1.1fr}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(17,24,39,.78);border:1px solid #a78bfa55;border-radius:24px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.45);min-width:0}
.metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:12px;margin-top:16px}
.metric{background:rgba(255,255,255,.05);border-radius:18px;padding:16px;min-width:0}
.metric b{font-size:clamp(22px,4vw,34px);display:block;color:var(--accent);overflow-wrap:anywhere}
.metric span,.fld span{color:#9fb0c3;font-size:13px}
form{display:flex;flex-wrap:wrap;gap:12px;align-items:end}
.fld{display:flex;flex-direction:column;gap:6px;flex:1 1 150px;min-width:0}
.fld.wide{flex:1 1 100%}
.fld.check{flex-direction:row;align-items:center;gap:10px;background:rgba(255,255,255,.04);padding:12px;border-radius:14px}
input,select,textarea{background:#0a0f1a;border:1px solid #334155;color:#eef2f8;border-radius:12px;padding:12px;font-size:16px;width:100%;font-family:inherit}
input[type=checkbox]{width:22px;height:22px;accent-color:var(--accent);flex:none}
button.go{background:var(--accent);color:#08101c;border:0;border-radius:999px;padding:13px 26px;font-weight:900;cursor:pointer}
button.ghost{background:transparent;color:var(--accent);border:1px solid var(--accent);border-radius:999px;padding:12px 20px;font-weight:800;cursor:pointer}
table{width:100%;border-collapse:collapse;font-size:14px}
th,td{padding:9px 6px;border-bottom:1px solid rgba(255,255,255,.08);text-align:left;overflow-wrap:anywhere}
th{color:var(--accent)}td:last-child,th:last-child{text-align:right}
.scroll{overflow-x:auto}
.motif-note{color:#9fb0c3;text-align:center}
.notes li{margin:6px 0;color:#cbd5e1}
.disclaimer{border-color:#f59e0b66;color:#e7dcc3;line-height:1.55}
footer{color:#8fa1b5;margin-top:22px;font-size:13px}
svg.bars{width:100%;height:auto;display:block}
.target{width:min(320px,82vw);display:block;margin:4px auto;cursor:crosshair;filter:drop-shadow(0 16px 34px rgba(0,0,0,.5))}
</style></head><body><div class="wrap">
<header><div><div class="badge">ARA 1764</div><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<div class="grid">
<section class="card"><h2 data-i18n="hero"></h2><svg class="target" id="targetFace" viewBox="0 0 300 300" role="img"><circle cx="150" cy="150" r="145" fill="#f8fafc" stroke="#0b0f17" stroke-width="1.5"/><circle cx="150" cy="150" r="116" fill="#1e293b" stroke="#0b0f17" stroke-width="1.5"/><circle cx="150" cy="150" r="87" fill="#38bdf8" stroke="#0b0f17" stroke-width="1.5"/><circle cx="150" cy="150" r="58" fill="#ef4444" stroke="#0b0f17" stroke-width="1.5"/><circle cx="150" cy="150" r="29" fill="#facc15" stroke="#0b0f17" stroke-width="1.5"/><circle cx="150" cy="150" r="10" fill="#facc15" stroke="#0b0f17" stroke-width="1.5"/><circle cx="150" cy="150" r="2.5" fill="#0b0f17"/></svg><p class="motif-note" data-i18n="note_click"></p><div id="hero"></div><div class="metrics" id="metrics"></div></section>
<section class="card"><h2 data-i18n="inputs"></h2>
<form id="form"><label class="fld"><span data-i18n="in_distanceM"></span><input id="f_distanceM" type="number" step="any" value="70"></label><label class="fld wide"><span data-i18n="in_ends"></span><textarea id="f_ends" rows="5">[[{"score": 10, "x": true, "dx": 1.2, "dy": 0.8}, {"score": 10, "dx": -2.0, "dy": 1.5}, {"score": 9, "dx": 3.4, "dy": -1.0}, {"score": 9, "dx": 2.2, "dy": 2.8}, {"score": 8, "dx": 5.1, "dy": -3.2}, {"score": 10, "x": true, "dx": 0.4, "dy": -0.6}], [{"score": 9, "dx": 2.8, "dy": 1.1}, {"score": 10, "dx": 1.0, "dy": -1.4}, {"score": 9, "dx": 4.0, "dy": 0.2}, {"score": 8, "dx": 6.0, "dy": -2.5}, {"score": 10, "dx": -1.2, "dy": 0.9}, {"score": 9, "dx": 3.1, "dy": 3.0}]]</textarea></label><button class="go" type="submit" data-i18n="calculate"></button>
<button class="ghost" type="button" id="demoBtn" data-i18n="demo"></button></form>
<h2 style="margin-top:20px" data-i18n="result"></h2><div id="rows"></div>
<div class="scroll" id="tableWrap"></div>
<h2 style="margin-top:18px" data-i18n="notes"></h2><ul class="notes" id="notes"></ul></section>
</div>
<section class="card disclaimer" style="margin-top:18px"><h2 data-i18n="disclaimer"></h2><p data-i18n="disclaimerText"></p></section>
<footer data-i18n="footer"></footer></div>
<script>
var I18N = {"en": {"subtitle": "Score the ends, read the group and move the sight with evidence.", "hero": "Target face and group", "inputs": "Your inputs", "calculate": "Calculate", "demo": "Load demo", "result": "Result", "notes": "Notes", "disclaimer": "Honest limits & safety", "footer": "ARA 1764 · local and private · 127.0.0.1:17640 · no data leaves this machine", "error": "Check the inputs and try again.", "language": "Language", "title": "Archery Score Lab", "in_distanceM": "Distance (m)", "in_ends": "Ends JSON (score, dx, dy in cm)", "m_total": "Total score", "m_avg": "Average arrow", "m_x": "X count", "m_group": "Group radius (cm)", "r_centroid": "Group centre dx, dy (cm)", "r_sight": "Sight move", "r_bestEnd": "Best end", "r_consistency": "Consistency /100", "r_recommendation": "Recommendation", "sight_left": "Move sight left", "sight_right": "Move sight right", "sight_centered": "Windage centred: leave the sight", "rec_tight": "Tight group: trust the sight mark", "rec_form": "Group is wide: work form before moving the sight", "rec_shift": "Group is tight but off-centre: move the sight", "h_end": "End", "h_arrows": "Arrows", "h_subtotal": "Subtotal", "h_avg": "Average", "note_wind": "Log wind with every end; a group without context misleads.", "note_click": "Click the target face to add an arrow to the JSON.", "note_range": "Only shoot where it is legal and safe to do so.", "disclaimerText": "Scoring and sight-mark aid only. Shoot only at a proper range with a safe backstop, follow range commands and local law, and never draw toward anything you do not intend to shoot. Sight suggestions are estimates from your logged arrows."}, "pt": {"subtitle": "Pontue as séries, leia o agrupamento e ajuste a mira com evidência.", "hero": "Alvo e agrupamento", "inputs": "Suas entradas", "calculate": "Calcular", "demo": "Carregar demo", "result": "Resultado", "notes": "Notas", "disclaimer": "Limites honestos e segurança", "footer": "ARA 1764 · local e privado · 127.0.0.1:17640 · nenhum dado sai desta máquina", "error": "Confira as entradas e tente de novo.", "language": "Idioma", "title": "Archery Score Lab", "in_distanceM": "Distância (m)", "in_ends": "Séries JSON (score, dx, dy em cm)", "m_total": "Pontuação total", "m_avg": "Média por flecha", "m_x": "Quantidade de X", "m_group": "Raio do agrupamento (cm)", "r_centroid": "Centro do grupo dx, dy (cm)", "r_sight": "Ajuste de mira", "r_bestEnd": "Melhor série", "r_consistency": "Consistência /100", "r_recommendation": "Recomendação", "sight_left": "Mova a mira para a esquerda", "sight_right": "Mova a mira para a direita", "sight_centered": "Deriva centrada: deixe a mira", "rec_tight": "Agrupamento fechado: confie na marca de mira", "rec_form": "Agrupamento aberto: trabalhe a forma antes da mira", "rec_shift": "Grupo fechado mas fora do centro: mova a mira", "h_end": "Série", "h_arrows": "Flechas", "h_subtotal": "Subtotal", "h_avg": "Média", "note_wind": "Registre o vento em cada série; grupo sem contexto engana.", "note_click": "Clique no alvo para adicionar uma flecha ao JSON.", "note_range": "Atire apenas onde é legal e seguro.", "disclaimerText": "Apenas ajuda de pontuação e mira. Atire só em estande adequado com para-balas seguro, siga os comandos do estande e a lei local, e nunca aponte para algo que não pretende atingir. Sugestões de mira são estimativas das flechas registradas."}, "es": {"subtitle": "Puntúa las tandas, lee el grupo y mueve la mira con evidencia.", "hero": "Diana y grupo", "inputs": "Tus datos", "calculate": "Calcular", "demo": "Cargar demo", "result": "Resultado", "notes": "Notas", "disclaimer": "Límites honestos y seguridad", "footer": "ARA 1764 · local y privado · 127.0.0.1:17640 · ningún dato sale de esta máquina", "error": "Revisa los datos e inténtalo de nuevo.", "language": "Idioma", "title": "Archery Score Lab", "in_distanceM": "Distancia (m)", "in_ends": "Tandas JSON (score, dx, dy en cm)", "m_total": "Puntuación total", "m_avg": "Media por flecha", "m_x": "Cantidad de X", "m_group": "Radio del grupo (cm)", "r_centroid": "Centro del grupo dx, dy (cm)", "r_sight": "Ajuste de mira", "r_bestEnd": "Mejor tanda", "r_consistency": "Consistencia /100", "r_recommendation": "Recomendación", "sight_left": "Mueve la mira a la izquierda", "sight_right": "Mueve la mira a la derecha", "sight_centered": "Deriva centrada: deja la mira", "rec_tight": "Grupo cerrado: confía en la marca de mira", "rec_form": "Grupo abierto: trabaja la forma antes que la mira", "rec_shift": "Grupo cerrado pero descentrado: mueve la mira", "h_end": "Tanda", "h_arrows": "Flechas", "h_subtotal": "Subtotal", "h_avg": "Media", "note_wind": "Registra el viento en cada tanda; un grupo sin contexto engaña.", "note_click": "Haz clic en la diana para añadir una flecha al JSON.", "note_range": "Dispara solo donde sea legal y seguro.", "disclaimerText": "Solo ayuda de puntuación y mira. Dispara solo en un campo adecuado con parapeto seguro, sigue las órdenes del campo y la ley local, y nunca apuntes a algo que no pretendas alcanzar. Las sugerencias de mira son estimaciones de tus flechas registradas."}};
var FIELDS = [{"id": "distanceM", "type": "number"}, {"id": "ends", "type": "textarea"}];
var lang = localStorage.getItem("ara1764-lang") || "en";
if (!I18N[lang]) lang = "en";
var last = null;
function t(k){ return (I18N[lang] && I18N[lang][k]) || I18N.en[k] || k; }
function val(v){ v = String(v); return v.charAt(0) === "@" ? t(v.slice(1)) : v; }
function esc(s){ return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;"); }
function applyLang(){
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.querySelectorAll("[data-i18n]").forEach(function(el){ el.textContent = t(el.dataset.i18n); });
  document.querySelectorAll(".langs button").forEach(function(b){ b.classList.toggle("on", b.dataset.lang === lang); });
  if (last) render(last);
}
document.querySelectorAll(".langs button").forEach(function(b){ b.onclick = function(){
  lang = b.dataset.lang; localStorage.setItem("ara1764-lang", lang); applyLang();
}; });
function render(d){
  last = d;
  document.getElementById("metrics").innerHTML = d.metrics.map(function(m){
    return '<div class="metric"><b>' + esc(val(m.v)) + '</b><span>' + esc(t("m_" + m.k)) + '</span></div>';
  }).join("");
  document.getElementById("rows").innerHTML = "<table>" + d.rows.map(function(r){
    return "<tr><td>" + esc(t("r_" + r.k)) + "</td><td>" + esc(val(r.v)) + "</td></tr>";
  }).join("") + "</table>";
  if (d.table && d.table.rows.length) {
    document.getElementById("tableWrap").innerHTML = "<table><tr>" +
      d.table.headers.map(function(h){ return "<th>" + esc(t("h_" + h)) + "</th>"; }).join("") + "</tr>" +
      d.table.rows.map(function(row){ return "<tr>" + row.map(function(c){ return "<td>" + esc(val(c)) + "</td>"; }).join("") + "</tr>"; }).join("") +
      "</table>";
  } else document.getElementById("tableWrap").innerHTML = "";
  document.getElementById("notes").innerHTML = (d.notes || []).map(function(k){
    return "<li>" + esc(t(k)) + "</li>";
  }).join("");
  var values = d.hero.values, labels = d.hero.labels;
  var mx = Math.max.apply(null, values.concat([1]));
  var bw = 700 / Math.max(values.length, 1);
  var bars = values.map(function(v, i){
    var h = 18 + (v / mx) * 170, x = i * bw + 8, w = bw - 16;
    return '<rect x="' + x + '" y="' + (218 - h) + '" width="' + w + '" height="' + h + '" rx="9" fill="#a78bfa" opacity="' + (0.45 + 0.5 * v / mx) + '"/>' +
      '<text x="' + (x + w / 2) + '" y="' + (208 - h) + '" fill="#eef2f8" font-size="15" font-weight="700" text-anchor="middle">' + v + '</text>' +
      '<text x="' + (x + w / 2) + '" y="240" fill="#9fb0c3" font-size="13" text-anchor="middle">' + esc(labels[i]) + '</text>';
  }).join("");
  document.getElementById("hero").innerHTML = '<svg class="bars" viewBox="0 0 700 252">' + bars + "</svg>";
}
function loadDemo(){ fetch("/api/demo").then(function(r){ return r.json(); }).then(render); }
document.getElementById("demoBtn").onclick = loadDemo;
document.getElementById("form").onsubmit = function(e){
  e.preventDefault();
  var body = {}, safety = {}, hasSafety = false;
  FIELDS.forEach(function(f){
    var el = document.getElementById("f_" + f.id);
    if (f.type === "number") body[f.id] = parseFloat(el.value);
    else if (f.type === "checkbox") { safety[f.id] = el.checked; hasSafety = true; }
    else if (f.type === "textarea") { try { body[f.id] = JSON.parse(el.value); } catch (err) { body[f.id] = []; } }
    else body[f.id] = el.value;
  });
  if (hasSafety) body.safety = safety;
  fetch("/api/score", {method:"POST", headers:{"Content-Type":"application/json"}, body:JSON.stringify(body)})
    .then(function(r){ if (!r.ok) throw new Error("bad"); return r.json(); })
    .then(render)
    .catch(function(){ document.getElementById("rows").innerHTML = "<p>" + esc(t("error")) + "</p>"; });
};
document.getElementById("targetFace").addEventListener("click",function(ev){var r=ev.currentTarget.getBoundingClientRect();var dx=Math.round(((ev.clientX-r.left)/r.width*300-150)/2.4*10)/10;var dy=Math.round((150-(ev.clientY-r.top)/r.height*300)/2.4*10)/10;var rad=Math.sqrt(dx*dx+dy*dy);var score=Math.max(0,10-Math.floor(rad/6.05));var ta=document.getElementById("f_ends");try{var ends=JSON.parse(ta.value);if(!Array.isArray(ends[0]))ends=[ends];ends[ends.length-1].push({score:score,dx:dx,dy:dy});ta.value=JSON.stringify(ends);}catch(e){}});
applyLang(); loadDemo();
</script></body></html>
`
