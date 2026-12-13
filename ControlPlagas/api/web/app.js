// Panel web de PlagaControl: consume los servicios web REST del sistema
// con fetch y muestra los datos JSON en tablas. Para no ejecutar HTML que
// venga en los datos, todo se escribe con textContent (nunca innerHTML).

const $ = (id) => document.getElementById(id);
let nombreCliente = {};
let nombreTecnico = {};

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

function mensaje(texto, tipo) {
  const m = $("mensaje");
  m.textContent = texto;
  m.className = tipo;
}

// ---------- Pestañas ----------

document.querySelectorAll("#pestanas button").forEach((b) =>
  b.addEventListener("click", () => {
    document.querySelectorAll("#pestanas button").forEach((x) => x.classList.toggle("activa", x === b));
    document.querySelectorAll(".panel-op").forEach((p) => p.classList.toggle("activa", p.id === b.dataset.pestana));
    mensaje("", "");
  }));

// ---------- Listas desplegables ----------

// llenarListas llena cada <select data-lista="..."> con los datos actuales y
// conserva la opción elegida cuando el panel se actualiza.
function llenarListas(listas) {
  document.querySelectorAll("select[data-lista]").forEach((select) => {
    const items = listas[select.dataset.lista] || [];
    const elegido = select.value;
    select.replaceChildren();
    if (select.dataset.vacio) select.append(new Option(select.dataset.vacio, "0"));
    if (items.length === 0 && !select.dataset.vacio) select.append(new Option("(no hay)", ""));
    for (const [valor, texto] of items) select.append(new Option(texto, valor));
    if ([...select.options].some((o) => o.value === elegido)) select.value = elegido;
  });
}

// ---------- Carga de datos ----------

async function cargar() {
  const [ind, clientes, tecnicos, tipos, servicios, productos, inspecciones, alertas] = await Promise.all([
    api("/api/indicadores"), api("/api/clientes"), api("/api/tecnicos"),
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

  nombreCliente = Object.fromEntries(clientes.map((c) => [c.id, c.nombre]));
  nombreTecnico = Object.fromEntries(tecnicos.map((t) => [t.id, t.nombre]));
  const cliente = (id) => nombreCliente[id] || "#" + id;

  llenarListas({
    clientes: clientes.map((c) => [c.id, `#${c.id} ${c.nombre}`]),
    tecnicos: tecnicos.map((t) => [t.id, `#${t.id} ${t.nombre} (${t.activo ? "activo" : "inactivo"})`]),
    tecnicosActivos: tecnicos.filter((t) => t.activo).map((t) => [t.id, `#${t.id} ${t.nombre} (${t.especialidad})`]),
    tipos: tipos.map((t) => [t.clave, t.nombre]),
    productos: productos.map((p) => [p.id, `#${p.id} ${p.nombre} (${p.stock} ${p.unidad})`]),
    serviciosProgramados: servicios.filter((s) => s.estado === "programado")
      .map((s) => [s.id, `#${s.id} ${s.fecha} ${s.nombre_tipo} · ${cliente(s.id_cliente)}`]),
    serviciosAbiertos: servicios.filter((s) => s.estado === "programado" || s.estado === "en curso")
      .map((s) => [s.id, `#${s.id} ${s.fecha} ${s.nombre_tipo} (${s.estado})`]),
    inspProgramadas: inspecciones.filter((i) => i.estado === "programada")
      .map((i) => [i.id, `#${i.id} ${i.fecha_visita} · ${cliente(i.id_cliente)}`]),
    inspPendientes: inspecciones.filter((i) => i.estado === "realizada" && !i.fecha_informe)
      .map((i) => [i.id, `#${i.id} visita ${i.fecha_visita} · vence ${i.fecha_limite_informe}`]),
  });

  const tS = $("tServicios"); tS.replaceChildren();
  for (const s of servicios) {
    fila(tS, [s.id, s.fecha, s.nombre_tipo, cliente(s.id_cliente), s.area_m2, "$" + s.costo_usd.toFixed(2),
      s.id_tecnico ? nombreTecnico[s.id_tecnico] || "#" + s.id_tecnico : "—",
      chip(s.estado, s.estado === "cancelado" ? "no" : s.estado === "programado" ? "pend" : "")]);
  }

  const tC = $("tClientes"); tC.replaceChildren();
  for (const c of clientes) fila(tC, [c.id, c.nombre, c.ruc, c.tipo, c.telefono]);

  const tT = $("tTecnicos"); tT.replaceChildren();
  for (const t of tecnicos) {
    fila(tT, [t.id, t.nombre, t.cedula, t.especialidad, chip(t.activo ? "activo" : "inactivo", t.activo ? "" : "inactivo")]);
  }

  const tP = $("tProductos"); tP.replaceChildren();
  for (const p of productos) fila(tP, [p.id, p.nombre, `${p.stock} ${p.unidad}`, p.stock_minimo, chip(p.nivel, p.nivel)]);

  const tA = $("tAlertas"); tA.replaceChildren();
  if (alertas.length === 0) fila(tA, ["—", "Sin alertas", "", ""]);
  for (const a of alertas) {
    fila(tA, [new Date(a.momento).toLocaleTimeString(), a.producto, `${a.stock} ${a.unidad}`, chip(a.nivel, a.nivel)]);
  }

  const tI = $("tInspecciones"); tI.replaceChildren();
  for (const i of inspecciones) {
    const res = i.estado === "programada" ? chip("programada", "pend") : chip(i.conforme ? "conforme" : "no conforme", i.conforme ? "" : "no");
    const inf = i.estado === "programada" ? "—" : i.fecha_informe
      ? chip(`${i.fecha_informe} · ${i.informe_a_tiempo ? "a tiempo" : "fuera de plazo"}`, i.informe_a_tiempo ? "" : "no")
      : chip("pendiente · vence " + i.fecha_limite_informe.slice(5), "pend");
    fila(tI, [i.id, i.fecha_visita, cliente(i.id_cliente), res, i.hallazgos || "—", inf]);
  }
}

// ---------- Formularios ----------

const num = (v) => Number(v || 0);

// Cada acción dice qué servicio web llamar con los datos del formulario
// y qué mensaje mostrar con la respuesta JSON.
const acciones = {
  registrarCliente: (f) => ({
    metodo: "POST", ruta: "/api/clientes",
    cuerpo: { nombre: f.get("nombre"), ruc: f.get("ruc"), telefono: f.get("telefono"), direccion: f.get("direccion"), tipo: f.get("tipo") },
    ok: (r) => `Cliente #${r.id} registrado: ${r.nombre}`,
  }),
  actualizarCliente: (f) => ({
    metodo: "PUT", ruta: `/api/clientes/${num(f.get("id"))}`,
    cuerpo: { telefono: f.get("telefono"), direccion: f.get("direccion") },
    ok: (r) => `Cliente #${r.id} actualizado: tel. ${r.telefono}, ${r.direccion}`,
  }),
  eliminarCliente: (f) => ({
    metodo: "DELETE", ruta: `/api/clientes/${num(f.get("id"))}`,
    confirmar: `¿Dar de baja al cliente ${nombreCliente[f.get("id")] || ""}?`,
    ok: (r) => `Cliente #${r.eliminado} dado de baja`,
  }),
  registrarTecnico: (f) => ({
    metodo: "POST", ruta: "/api/tecnicos",
    cuerpo: { nombre: f.get("nombre"), cedula: f.get("cedula"), especialidad: f.get("especialidad") },
    ok: (r) => `Técnico #${r.id} registrado: ${r.nombre} (${r.especialidad})`,
  }),
  estadoTecnico: (f) => ({
    metodo: "PUT", ruta: `/api/tecnicos/${num(f.get("id"))}/estado`,
    cuerpo: { activo: f.get("activo") === "true" },
    ok: (r) => `${r.nombre} ahora está ${r.activo ? "activo" : "inactivo"}`,
  }),
  programarServicio: (f) => ({
    metodo: "POST", ruta: "/api/servicios",
    cuerpo: { id_cliente: num(f.get("id_cliente")), tipo: f.get("tipo"), fecha: f.get("fecha"), area_m2: num(f.get("area_m2")), id_tecnico: num(f.get("id_tecnico")) },
    ok: (r) => `Servicio #${r.id} programado: ${r.nombre_tipo}, USD ${r.costo_usd.toFixed(2)}`,
  }),
  cotizar: (f) => ({
    metodo: "GET", ruta: `/api/servicios/cotizacion?tipo=${encodeURIComponent(f.get("tipo"))}&m2=${encodeURIComponent(f.get("m2"))}`,
    ok: (r) => `${r.nombre} para ${r.area_m2} m²: USD ${r.costo_usd.toFixed(2)} (${r.metodo})`,
  }),
  asignarTecnico: (f) => ({
    metodo: "PUT", ruta: `/api/servicios/${num(f.get("id"))}/tecnico`,
    cuerpo: { id_tecnico: num(f.get("id_tecnico")) },
    ok: (r) => `Servicio #${r.id} asignado a ${nombreTecnico[r.id_tecnico] || "#" + r.id_tecnico}`,
  }),
  estadoServicio: (f) => ({
    metodo: "PUT", ruta: `/api/servicios/${num(f.get("id"))}/estado`,
    cuerpo: { estado: f.get("estado") },
    ok: (r) => `Servicio #${r.id} ahora está ${r.estado}`,
  }),
  registrarProducto: (f) => ({
    metodo: "POST", ruta: "/api/productos",
    cuerpo: { nombre: f.get("nombre"), registro_sanitario: f.get("registro_sanitario"), unidad: f.get("unidad"), stock_inicial: num(f.get("stock_inicial")), stock_minimo: num(f.get("stock_minimo")) },
    ok: (r) => `Producto #${r.id} registrado: ${r.nombre}, stock ${r.stock} ${r.unidad}`,
  }),
  movimientoStock: (f) => {
    const tipo = f.get("tipo") === "consumos" ? "consumos" : "ingresos";
    return {
      metodo: "POST", ruta: `/api/productos/${num(f.get("id"))}/${tipo}`,
      cuerpo: { cantidad: num(f.get("cantidad")) },
      ok: (r) => `${tipo === "ingresos" ? "Compra registrada" : "Consumo registrado"}. ${r.producto.nombre}: stock ${r.producto.stock} ${r.producto.unidad}` +
        (r.alerta_reposicion ? " · ALERTA: hay que reponer" : ""),
      alerta: (r) => r.alerta_reposicion,
    };
  },
  programarInspeccion: (f) => ({
    metodo: "POST", ruta: "/api/inspecciones",
    cuerpo: { id_cliente: num(f.get("id_cliente")), fecha_visita: f.get("fecha_visita") },
    ok: (r) => `Inspección #${r.id} programada para el ${r.fecha_visita}`,
  }),
  resultadoInspeccion: (f) => ({
    metodo: "PUT", ruta: `/api/inspecciones/${num(f.get("id"))}/resultado`,
    cuerpo: { conforme: f.get("conforme") === "true", hallazgos: f.get("hallazgos") },
    ok: (r) => `Inspección #${r.id}: ${r.conforme ? "conforme" : "no conforme"}. Informe hasta el ${r.fecha_limite_informe}`,
  }),
  informeInspeccion: (f) => ({
    metodo: "PUT", ruta: `/api/inspecciones/${num(f.get("id"))}/informe`,
    cuerpo: { fecha_entrega: f.get("fecha_entrega") },
    ok: (r) => `Informe de la inspección #${r.id} entregado ${r.informe_a_tiempo ? "a tiempo" : "fuera de plazo"}`,
  }),
};

// Un solo manejador para todos los formularios.
document.querySelectorAll("form[data-accion]").forEach((form) =>
  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const def = acciones[form.dataset.accion](new FormData(form));
    if (def.confirmar && !window.confirm(def.confirmar)) return;
    try {
      const opciones = { method: def.metodo };
      if (def.cuerpo) opciones.body = JSON.stringify(def.cuerpo);
      const r = await api(def.ruta, opciones);
      mensaje(def.ok(r), def.alerta && def.alerta(r) ? "error" : "ok");
      form.querySelectorAll("input").forEach((i) => { i.value = ""; });
      setTimeout(() => cargar().catch(() => {}), 100); // da tiempo a que la goroutine registre la alerta
    } catch (err) {
      mensaje("Error: " + err.message, "error");
    }
  }));

cargar().catch((err) => mensaje("No se pudo conectar con el servidor: " + err.message, "error"));
setInterval(() => cargar().catch(() => {}), 15000);
