// Panel web de PlagaControl: consume los servicios web REST del sistema
// con fetch y muestra los datos JSON en tablas. Para no ejecutar HTML que
// venga en los datos, todo se escribe con textContent (nunca innerHTML).

const $ = (id) => document.getElementById(id);
let clientesPorId = {};

async function api(ruta, opciones = {}) {
  const r = await fetch(ruta, { headers: { "Content-Type": "application/json" }, ...opciones });
  const datos = await r.json();
  if (!r.ok) throw new Error(datos.error || r.statusText);
  return datos;
}

function fila(tbody, celdas) {
  const tr = document.createElement("tr");
  for (const c of celdas) {
    const td = document.createElement("td");
    if (c instanceof Node) td.appendChild(c); else td.textContent = c;
    tr.appendChild(td);
  }
  tbody.appendChild(tr);
}

function chip(texto, clase = "") {
  const s = document.createElement("span");
  s.className = "chip " + clase;
  s.textContent = texto;
  return s;
}

function opciones(select, items, texto, conVacio) {
  select.replaceChildren();
  if (conVacio) select.append(new Option(conVacio, "0"));
  for (const i of items) select.append(new Option(texto(i), i.id ?? i.clave));
}

function mensaje(texto, tipo) {
  const m = $("mensaje");
  m.textContent = texto;
  m.className = tipo;
}

async function cargar() {
  const [ind, clientes, tecnicos, tipos, servicios, productos, inspecciones, alertas] = await Promise.all([
    api("/api/indicadores"), api("/api/clientes"), api("/api/tecnicos?activos=true"),
    api("/api/servicios/tipos"), api("/api/servicios"), api("/api/productos"),
    api("/api/inspecciones"), api("/api/alertas"),
  ]);

  // Indicadores
  const kpis = [
    [ind.clientes, "Clientes"],
    [ind.tecnicos_activos, "Técnicos activos"],
    [ind.servicios_por_estado.programado + ind.servicios_por_estado["en curso"], "Servicios pendientes"],
    ["$" + ind.ingresos_finalizados_usd.toFixed(2), "Ingresos de servicios finalizados"],
    [ind.productos_por_reponer, "Productos por reponer"],
    [ind.cumplimiento_calidad_pct + " %", "Inspecciones conformes"],
    [ind.cumplimiento_informes_pct + " %", "Informes a tiempo"],
  ];
  $("kpis").replaceChildren(...kpis.map(([v, e]) => {
    const d = document.createElement("div");
    d.className = "kpi";
    const a = document.createElement("div"); a.className = "valor"; a.textContent = v;
    const b = document.createElement("div"); b.className = "etq"; b.textContent = e;
    d.append(a, b);
    return d;
  }));
  $("hora").textContent = "Actualizado " + new Date(ind.generado_en).toLocaleTimeString();

  clientesPorId = Object.fromEntries(clientes.map((c) => [c.id, c.nombre]));
  opciones($("selCliente"), clientes, (c) => `#${c.id} ${c.nombre}`);
  opciones($("selTipo"), tipos, (t) => t.nombre);
  opciones($("selTecnico"), tecnicos, (t) => `#${t.id} ${t.nombre} (${t.especialidad})`, "Sin asignar");
  opciones($("selProducto"), productos, (p) => `#${p.id} ${p.nombre}`);

  const tS = $("tServicios"); tS.replaceChildren();
  for (const s of servicios) {
    fila(tS, [s.id, s.fecha, s.nombre_tipo, clientesPorId[s.id_cliente] || "#" + s.id_cliente,
      s.area_m2, "$" + s.costo_usd.toFixed(2), s.id_tecnico ? "#" + s.id_tecnico : "—", chip(s.estado)]);
  }

  const tP = $("tProductos"); tP.replaceChildren();
  for (const p of productos) {
    fila(tP, [p.id, p.nombre, `${p.stock} ${p.unidad}`, p.stock_minimo, chip(p.nivel, p.nivel)]);
  }

  const tI = $("tInspecciones"); tI.replaceChildren();
  for (const i of inspecciones) {
    const res = i.estado === "programada" ? chip("programada", "pend") : chip(i.conforme ? "conforme" : "no conforme", i.conforme ? "" : "no");
    const inf = i.estado === "programada" ? "—" : i.fecha_informe
      ? chip(i.informe_a_tiempo ? "a tiempo" : "fuera de plazo", i.informe_a_tiempo ? "" : "no")
      : chip("pendiente · vence " + i.fecha_limite_informe.slice(5), "pend");
    fila(tI, [i.id, i.fecha_visita, clientesPorId[i.id_cliente] || "#" + i.id_cliente, res, inf]);
  }

  const tC = $("tClientes"); tC.replaceChildren();
  for (const c of clientes) fila(tC, [c.id, c.nombre, c.tipo, c.telefono]);

  const tA = $("tAlertas"); tA.replaceChildren();
  if (alertas.length === 0) fila(tA, ["—", "Sin alertas", "", ""]);
  for (const a of alertas) {
    fila(tA, [new Date(a.momento).toLocaleTimeString(), a.producto, `${a.stock} ${a.unidad}`, chip(a.nivel, a.nivel)]);
  }
}

$("formServicio").addEventListener("submit", async (e) => {
  e.preventDefault();
  const f = new FormData(e.target);
  try {
    const o = await api("/api/servicios", {
      method: "POST",
      body: JSON.stringify({
        id_cliente: Number(f.get("id_cliente")), tipo: f.get("tipo"), fecha: f.get("fecha"),
        area_m2: Number(f.get("area_m2")), id_tecnico: Number(f.get("id_tecnico")),
      }),
    });
    mensaje(`Servicio #${o.id} programado: ${o.nombre_tipo}, USD ${o.costo_usd.toFixed(2)}`, "ok");
    e.target.reset();
    cargar();
  } catch (err) { mensaje("Error: " + err.message, "error"); }
});

$("formConsumo").addEventListener("submit", async (e) => {
  e.preventDefault();
  const f = new FormData(e.target);
  try {
    const r = await api(`/api/productos/${f.get("id")}/consumos`, {
      method: "POST", body: JSON.stringify({ cantidad: Number(f.get("cantidad")) }),
    });
    mensaje(`Consumo registrado. ${r.producto.nombre}: quedan ${r.producto.stock} ${r.producto.unidad}` +
      (r.alerta_reposicion ? " · ALERTA: hay que reponer" : ""), r.alerta_reposicion ? "error" : "ok");
    e.target.reset();
    setTimeout(cargar, 100); // da tiempo a que la goroutine registre la alerta
  } catch (err) { mensaje("Error: " + err.message, "error"); }
});

cargar().catch((err) => mensaje("No se pudo conectar con el servidor: " + err.message, "error"));
setInterval(() => cargar().catch(() => {}), 15000);
