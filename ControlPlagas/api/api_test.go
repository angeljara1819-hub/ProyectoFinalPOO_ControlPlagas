package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"controlplagas/sistema"
)

// servidorDePrueba levanta el servidor real con httptest y datos de ejemplo.
func servidorDePrueba(t *testing.T) *httptest.Server {
	t.Helper()
	sis := sistema.Nuevo(nil)
	if err := sis.CargarDatosDeEjemplo(); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(NuevoServidor(sis, nil))
	t.Cleanup(func() { ts.Close(); sis.Cerrar() })
	return ts
}

// pedir hace una petición y devuelve el código y el cuerpo deserializado.
func pedir(t *testing.T, ts *httptest.Server, metodo, ruta, cuerpo string) (int, any) {
	t.Helper()
	var body io.Reader
	if cuerpo != "" {
		body = strings.NewReader(cuerpo)
	}
	req, err := http.NewRequest(metodo, ts.URL+ruta, body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("%s %s: Content-Type %q", metodo, ruta, ct)
	}
	var datos any
	if err := json.NewDecoder(resp.Body).Decode(&datos); err != nil {
		t.Fatalf("%s %s: JSON inválido: %v", metodo, ruta, err)
	}
	return resp.StatusCode, datos
}

// TestServiciosWeb prueba cada servicio web con su código HTTP esperado.
func TestServiciosWeb(t *testing.T) {
	ts := servidorDePrueba(t)
	casos := []struct {
		nombre, metodo, ruta, cuerpo string
		codigo                       int
	}{
		// Clientes
		{"listar clientes", "GET", "/api/clientes", "", 200},
		{"filtrar clientes", "GET", "/api/clientes?tipo=comercial", "", 200},
		{"registrar cliente", "POST", "/api/clientes", `{"nombre":"Hotel Quito","ruc":"1790011122001","telefono":"022544600","direccion":"Av. González Suárez","tipo":"comercial"}`, 201},
		{"RUC repetido", "POST", "/api/clientes", `{"nombre":"Otro","ruc":"1790011122001","telefono":"022544600","direccion":"X","tipo":"comercial"}`, 409},
		{"cliente inválido", "POST", "/api/clientes", `{"nombre":"","ruc":"1","telefono":"1","direccion":"","tipo":"x"}`, 400},
		{"campo desconocido", "POST", "/api/clientes", `{"nombre":"A","hackeo":true}`, 400},
		{"JSON roto", "POST", "/api/clientes", `{"nombre":`, 400},
		{"obtener cliente", "GET", "/api/clientes/1", "", 200},
		{"cliente inexistente", "GET", "/api/clientes/999", "", 404},
		{"ID no numérico", "GET", "/api/clientes/abc", "", 400},
		{"actualizar cliente", "PUT", "/api/clientes/2", `{"telefono":"0991234567"}`, 200},
		{"eliminar con pendientes", "DELETE", "/api/clientes/4", "", 409},
		// Técnicos
		{"listar técnicos", "GET", "/api/tecnicos?activos=true", "", 200},
		{"registrar técnico", "POST", "/api/tecnicos", `{"nombre":"Rosa Vega","cedula":"1755544433","especialidad":"voladores"}`, 201},
		{"desactivar técnico", "PUT", "/api/tecnicos/4/estado", `{"activo":false}`, 200},
		// Servicios
		{"tipos de servicio", "GET", "/api/servicios/tipos", "", 200},
		{"cotizar", "GET", "/api/servicios/cotizacion?tipo=roedores&m2=800", "", 200},
		{"cotizar área inválida", "GET", "/api/servicios/cotizacion?tipo=roedores&m2=-1", "", 400},
		{"listar servicios", "GET", "/api/servicios?fecha=2026-12-14", "", 200},
		{"programar servicio", "POST", "/api/servicios", `{"id_cliente":1,"tipo":"voladores","fecha":"2026-12-20","area_m2":120,"id_tecnico":3}`, 201},
		{"técnico sin especialidad", "POST", "/api/servicios", `{"id_cliente":1,"tipo":"rastreros","fecha":"2026-12-20","area_m2":120,"id_tecnico":2}`, 409},
		{"obtener servicio", "GET", "/api/servicios/1", "", 200},
		{"asignar técnico", "PUT", "/api/servicios/4/tecnico", `{"id_tecnico":1}`, 200},
		{"iniciar servicio", "PUT", "/api/servicios/4/estado", `{"estado":"en curso"}`, 200},
		{"transición inválida", "PUT", "/api/servicios/1/estado", `{"estado":"programado"}`, 409},
		// Inventario
		{"listar productos", "GET", "/api/productos", "", 200},
		{"registrar producto", "POST", "/api/productos", `{"nombre":"Trampa adhesiva","registro_sanitario":"REG-TRA-0101","unidad":"unidades","stock_inicial":40,"stock_minimo":10}`, 201},
		{"ingresar stock", "POST", "/api/productos/2/ingresos", `{"cantidad":10}`, 200},
		{"registrar consumo", "POST", "/api/productos/1/consumos", `{"cantidad":2}`, 200},
		{"consumo sin stock", "POST", "/api/productos/3/consumos", `{"cantidad":500}`, 409},
		{"historial de alertas", "GET", "/api/alertas", "", 200},
		// Inspecciones
		{"listar inspecciones", "GET", "/api/inspecciones?pendientes=true", "", 200},
		{"programar inspección", "POST", "/api/inspecciones", `{"id_cliente":2,"fecha_visita":"2026-12-21"}`, 201},
		{"registrar resultado", "PUT", "/api/inspecciones/4/resultado", `{"conforme":true}`, 200},
		{"registrar informe", "PUT", "/api/inspecciones/2/informe", `{"fecha_entrega":"2026-12-06"}`, 200},
		// Indicadores
		{"indicadores", "GET", "/api/indicadores", "", 200},
		{"estado", "GET", "/api/estado", "", 200},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			codigo, cuerpo := pedir(t, ts, c.metodo, c.ruta, c.cuerpo)
			if codigo != c.codigo {
				t.Errorf("%s %s: código %d, se esperaba %d (respuesta: %v)", c.metodo, c.ruta, codigo, c.codigo, cuerpo)
			}
		})
	}
}

// TestSerializacion comprueba que el JSON tiene los campos esperados.
func TestSerializacion(t *testing.T) {
	ts := servidorDePrueba(t)
	_, datos := pedir(t, ts, "POST", "/api/servicios",
		`{"id_cliente":3,"tipo":"roedores","fecha":"2026-12-22","area_m2":1200,"id_tecnico":2}`)
	orden := datos.(map[string]any)
	if orden["tipo"] != "roedores" || orden["costo_usd"] != 522.0 || orden["estado"] != "programado" {
		t.Errorf("orden serializada: %v", orden)
	}

	_, datos = pedir(t, ts, "GET", "/api/clientes/1", "")
	cliente := datos.(map[string]any)["cliente"].(map[string]any)
	for _, campo := range []string{"id", "nombre", "ruc", "telefono", "direccion", "tipo"} {
		if _, ok := cliente[campo]; !ok {
			t.Errorf("al cliente le falta el campo %q", campo)
		}
	}
}

func TestPanelWeb(t *testing.T) {
	ts := servidorDePrueba(t)
	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	html, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || !strings.Contains(string(html), "PlagaControl") {
		t.Errorf("panel: código %d", resp.StatusCode)
	}
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Error("faltan las cabeceras de seguridad")
	}
}
