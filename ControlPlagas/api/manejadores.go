package api

import (
	"net/http"
	"strconv"
	"time"

	"controlplagas/clientes"
	"controlplagas/errores"
	"controlplagas/inspecciones"
	"controlplagas/productos"
	"controlplagas/servicios"
	"controlplagas/tecnicos"
	"controlplagas/validar"
)

// ---------- 1. Clientes ----------

// GET /api/clientes?tipo=comercial
func (s *Servidor) listarClientes(w http.ResponseWriter, r *http.Request) {
	lista, err := s.sis.Clientes.Listar(r.URL.Query().Get("tipo"))
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, lista)
}

// POST /api/clientes
func (s *Servidor) registrarCliente(w http.ResponseWriter, r *http.Request) {
	var datos clientes.Datos
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	c, err := s.sis.Clientes.Registrar(datos)
	if err != nil {
		responderError(w, err)
		return
	}
	w.Header().Set("Location", "/api/clientes/"+strconv.Itoa(c.ID()))
	responderJSON(w, http.StatusCreated, c)
}

// GET /api/clientes/{id}: el cliente con sus servicios e inspecciones.
func (s *Servidor) obtenerCliente(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err != nil {
		responderError(w, err)
		return
	}
	c, err := s.sis.Clientes.Obtener(id)
	if err != nil {
		responderError(w, err)
		return
	}
	calidad, informes := s.sis.Inspecciones.Cumplimiento(id)
	responderJSON(w, http.StatusOK, map[string]any{
		"cliente":                   c,
		"servicios":                 s.sis.Servicios.Listar(servicios.Filtro{IDCliente: id}),
		"inspecciones":              s.sis.Inspecciones.Listar(inspecciones.Filtro{IDCliente: id}),
		"cumplimiento_calidad_pct":  calidad,
		"cumplimiento_informes_pct": informes,
	})
}

// PUT /api/clientes/{id} con {"telefono": "...", "direccion": "..."}
func (s *Servidor) actualizarCliente(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err != nil {
		responderError(w, err)
		return
	}
	var datos struct {
		Telefono  string `json:"telefono"`
		Direccion string `json:"direccion"`
	}
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	if datos.Telefono == "" && datos.Direccion == "" {
		responderError(w, errores.Validacion("cuerpo", "envíe telefono o direccion"))
		return
	}
	c, err := s.sis.Clientes.ActualizarContacto(id, datos.Telefono, datos.Direccion)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, c)
}

// DELETE /api/clientes/{id}
func (s *Servidor) eliminarCliente(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err != nil {
		responderError(w, err)
		return
	}
	if err := s.sis.EliminarCliente(id); err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]any{"eliminado": id})
}

// ---------- 2. Técnicos ----------

// GET /api/tecnicos?activos=true
func (s *Servidor) listarTecnicos(w http.ResponseWriter, r *http.Request) {
	soloActivos := r.URL.Query().Get("activos") == "true"
	responderJSON(w, http.StatusOK, s.sis.Tecnicos.Listar(soloActivos))
}

// POST /api/tecnicos
func (s *Servidor) registrarTecnico(w http.ResponseWriter, r *http.Request) {
	var datos tecnicos.Datos
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	t, err := s.sis.Tecnicos.Registrar(datos)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusCreated, t)
}

// PUT /api/tecnicos/{id}/estado con {"activo": false}
func (s *Servidor) cambiarEstadoTecnico(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err != nil {
		responderError(w, err)
		return
	}
	var datos struct {
		Activo *bool `json:"activo"`
	}
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	if datos.Activo == nil {
		responderError(w, errores.Validacion("activo", "es obligatorio (true o false)"))
		return
	}
	t, err := s.sis.CambiarEstadoTecnico(id, *datos.Activo)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, t)
}

// ---------- 3. Servicios ----------

// tipoJSON es la forma de un tipo de servicio en la respuesta.
type tipoJSON struct {
	Clave       string  `json:"clave"`
	Nombre      string  `json:"nombre"`
	Metodo      string  `json:"metodo"`
	CostoMinimo float64 `json:"costo_minimo_usd"`
}

// GET /api/servicios/tipos: recorre la interfaz TipoServicio de cada tipo.
func (s *Servidor) tiposDeServicio(w http.ResponseWriter, r *http.Request) {
	lista := []tipoJSON{}
	for _, t := range servicios.Tipos() {
		lista = append(lista, tipoJSON{t.Clave(), t.Nombre(), t.Metodo(), servicios.CostoMinimo})
	}
	responderJSON(w, http.StatusOK, lista)
}

// GET /api/servicios/cotizacion?tipo=roedores&m2=800
func (s *Servidor) cotizarServicio(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	m2, err := strconv.ParseFloat(q.Get("m2"), 64)
	if err != nil {
		responderError(w, errores.Validacion("m2", "debe ser un número"))
		return
	}
	tipo, costo, err := servicios.Cotizar(q.Get("tipo"), m2)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]any{
		"tipo": tipo.Clave(), "nombre": tipo.Nombre(), "metodo": tipo.Metodo(),
		"area_m2": m2, "costo_usd": costo,
	})
}

// GET /api/servicios?fecha=2026-12-14&cliente=1&estado=programado
func (s *Servidor) listarServicios(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	idCliente, err := enteroDeConsulta(r, "cliente")
	if err != nil {
		responderError(w, err)
		return
	}
	if f := q.Get("fecha"); f != "" {
		if _, _, err := validar.Fecha("fecha", f); err != nil {
			responderError(w, err)
			return
		}
	}
	responderJSON(w, http.StatusOK, s.sis.Servicios.Listar(servicios.Filtro{
		Fecha: q.Get("fecha"), IDCliente: idCliente, Estado: q.Get("estado"),
	}))
}

// POST /api/servicios
func (s *Servidor) programarServicio(w http.ResponseWriter, r *http.Request) {
	var datos servicios.Datos
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	o, err := s.sis.ProgramarServicio(datos)
	if err != nil {
		responderError(w, err)
		return
	}
	w.Header().Set("Location", "/api/servicios/"+strconv.Itoa(o.ID()))
	responderJSON(w, http.StatusCreated, o)
}

// GET /api/servicios/{id}
func (s *Servidor) obtenerServicio(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err != nil {
		responderError(w, err)
		return
	}
	o, err := s.sis.Servicios.Obtener(id)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, o)
}

// PUT /api/servicios/{id}/tecnico con {"id_tecnico": 3}
func (s *Servidor) asignarTecnico(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err != nil {
		responderError(w, err)
		return
	}
	var datos struct {
		IDTecnico int `json:"id_tecnico"`
	}
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	o, err := s.sis.AsignarTecnico(id, datos.IDTecnico)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, o)
}

// PUT /api/servicios/{id}/estado con {"estado": "en curso"}
func (s *Servidor) cambiarEstadoServicio(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err != nil {
		responderError(w, err)
		return
	}
	var datos struct {
		Estado string `json:"estado"`
	}
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	o, err := s.sis.Servicios.CambiarEstado(id, datos.Estado)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, o)
}

// ---------- 4. Inventario ----------

// GET /api/productos?reponer=true
func (s *Servidor) listarProductos(w http.ResponseWriter, r *http.Request) {
	soloReponer := r.URL.Query().Get("reponer") == "true"
	responderJSON(w, http.StatusOK, s.sis.Productos.Listar(soloReponer))
}

// POST /api/productos
func (s *Servidor) registrarProducto(w http.ResponseWriter, r *http.Request) {
	var datos productos.Datos
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	p, err := s.sis.Productos.Registrar(datos)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusCreated, p)
}

// cantidadJSON es el cuerpo de un ingreso o un consumo: {"cantidad": 2.5}
type cantidadJSON struct {
	Cantidad float64 `json:"cantidad"`
}

// POST /api/productos/{id}/ingresos
func (s *Servidor) ingresarStock(w http.ResponseWriter, r *http.Request) {
	s.movimientoDeStock(w, r, s.sis.Productos.Ingresar)
}

// POST /api/productos/{id}/consumos
func (s *Servidor) registrarConsumo(w http.ResponseWriter, r *http.Request) {
	s.movimientoDeStock(w, r, s.sis.Productos.Consumir)
}

// movimientoDeStock recibe la operación como función (ingresar o consumir):
// así los dos servicios web comparten la lectura y las respuestas.
func (s *Servidor) movimientoDeStock(w http.ResponseWriter, r *http.Request, operacion func(int, float64) (productos.Producto, error)) {
	id, err := idDeRuta(r)
	if err != nil {
		responderError(w, err)
		return
	}
	var datos cantidadJSON
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	p, err := operacion(id, datos.Cantidad)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, map[string]any{
		"producto": p, "alerta_reposicion": p.NecesitaReposicion(),
	})
}

// GET /api/alertas: historial que guardó la goroutine monitor.
func (s *Servidor) historialAlertas(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, s.sis.HistorialAlertas())
}

// ---------- 5. Inspecciones ----------

// GET /api/inspecciones?fecha=...&cliente=...&pendientes=true&no_conformes=true
func (s *Servidor) listarInspecciones(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	idCliente, err := enteroDeConsulta(r, "cliente")
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, s.sis.Inspecciones.Listar(inspecciones.Filtro{
		Fecha: q.Get("fecha"), IDCliente: idCliente,
		Pendientes: q.Get("pendientes") == "true", NoConformes: q.Get("no_conformes") == "true",
	}))
}

// POST /api/inspecciones
func (s *Servidor) programarInspeccion(w http.ResponseWriter, r *http.Request) {
	var datos inspecciones.Datos
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	i, err := s.sis.ProgramarInspeccion(datos)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusCreated, i)
}

// PUT /api/inspecciones/{id}/resultado con {"conforme": false, "hallazgos": "..."}
func (s *Servidor) registrarResultado(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err != nil {
		responderError(w, err)
		return
	}
	var datos inspecciones.Resultado
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	i, err := s.sis.Inspecciones.RegistrarResultado(id, datos)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, i)
}

// PUT /api/inspecciones/{id}/informe con {"fecha_entrega": "2026-12-05"}
func (s *Servidor) registrarInforme(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r)
	if err != nil {
		responderError(w, err)
		return
	}
	var datos struct {
		FechaEntrega string `json:"fecha_entrega"`
	}
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	i, err := s.sis.Inspecciones.RegistrarEntregaInforme(id, datos.FechaEntrega)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, i)
}

// ---------- 6. Indicadores ----------

// GET /api/indicadores: se calculan en paralelo con goroutines y un canal.
func (s *Servidor) indicadores(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, s.sis.CalcularIndicadores())
}

// GET /api/estado: comprueba que el servidor responde.
func (s *Servidor) estado(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, map[string]any{
		"sistema": "PlagaControl", "estado": "activo", "hora": time.Now().Format(time.RFC3339),
	})
}
