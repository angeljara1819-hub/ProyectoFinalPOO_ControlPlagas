// Package api publica PlagaControl como servicios web REST con JSON.
//
// Usa solo la librería estándar: net/http para el servidor y encoding/json
// para serializar (Marshal) y deserializar (Unmarshal) los datos. Las rutas
// usan los patrones de net/http desde Go 1.22: "GET /api/clientes/{id}".
//
// Cada petición la atiende net/http en su propia goroutine; por eso los
// repositorios del sistema están protegidos con mutex.
package api

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"time"

	"controlplagas/sistema"
)

//go:embed web
var archivosWeb embed.FS

// Servidor es el servidor web del sistema. Implementa la interfaz
// http.Handler con su método ServeHTTP.
type Servidor struct {
	sis *sistema.Sistema
	mux *http.ServeMux
	log *log.Logger // nil = no registra las peticiones
}

// NuevoServidor crea el servidor y registra todas las rutas.
// Si registro no es nil, escribe una línea por cada petición atendida.
func NuevoServidor(s *sistema.Sistema, registro *log.Logger) *Servidor {
	srv := &Servidor{sis: s, mux: http.NewServeMux(), log: registro}
	srv.rutas()
	return srv
}

// rutas asocia cada servicio web con su método HTTP y su ruta.
func (s *Servidor) rutas() {
	m := s.mux

	// 1. Clientes
	m.HandleFunc("GET /api/clientes", s.listarClientes)
	m.HandleFunc("POST /api/clientes", s.registrarCliente)
	m.HandleFunc("GET /api/clientes/{id}", s.obtenerCliente)
	m.HandleFunc("PUT /api/clientes/{id}", s.actualizarCliente)
	m.HandleFunc("DELETE /api/clientes/{id}", s.eliminarCliente)

	// 2. Técnicos
	m.HandleFunc("GET /api/tecnicos", s.listarTecnicos)
	m.HandleFunc("POST /api/tecnicos", s.registrarTecnico)
	m.HandleFunc("PUT /api/tecnicos/{id}/estado", s.cambiarEstadoTecnico)

	// 3. Servicios (órdenes de servicio)
	m.HandleFunc("GET /api/servicios/tipos", s.tiposDeServicio)
	m.HandleFunc("GET /api/servicios/cotizacion", s.cotizarServicio)
	m.HandleFunc("GET /api/servicios", s.listarServicios)
	m.HandleFunc("POST /api/servicios", s.programarServicio)
	m.HandleFunc("GET /api/servicios/{id}", s.obtenerServicio)
	m.HandleFunc("PUT /api/servicios/{id}/tecnico", s.asignarTecnico)
	m.HandleFunc("PUT /api/servicios/{id}/estado", s.cambiarEstadoServicio)

	// 4. Inventario de productos
	m.HandleFunc("GET /api/productos", s.listarProductos)
	m.HandleFunc("POST /api/productos", s.registrarProducto)
	m.HandleFunc("POST /api/productos/{id}/ingresos", s.ingresarStock)
	m.HandleFunc("POST /api/productos/{id}/consumos", s.registrarConsumo)
	m.HandleFunc("GET /api/alertas", s.historialAlertas)

	// 5. Inspecciones e informes técnicos
	m.HandleFunc("GET /api/inspecciones", s.listarInspecciones)
	m.HandleFunc("POST /api/inspecciones", s.programarInspeccion)
	m.HandleFunc("PUT /api/inspecciones/{id}/resultado", s.registrarResultado)
	m.HandleFunc("PUT /api/inspecciones/{id}/informe", s.registrarInforme)

	// 6. Indicadores y estado
	m.HandleFunc("GET /api/indicadores", s.indicadores)
	m.HandleFunc("GET /api/estado", s.estado)

	// Panel web (HTML, CSS y JS embebidos en el ejecutable).
	web, _ := fs.Sub(archivosWeb, "web")
	m.Handle("GET /", http.FileServerFS(web))
}

// ServeHTTP cumple la interfaz http.Handler: agrega cabeceras de seguridad,
// pasa la petición al enrutador y registra cuánto tardó.
func (s *Servidor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	inicio := time.Now()
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'")

	s.mux.ServeHTTP(w, r)

	if s.log != nil {
		s.log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(inicio).Round(time.Microsecond))
	}
}

// NuevoHTTPServer devuelve un http.Server con tiempos límite, para que un
// cliente lento no deje conexiones abiertas para siempre.
func NuevoHTTPServer(direccion string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              direccion,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
