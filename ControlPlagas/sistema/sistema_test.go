package sistema

import (
	"errors"
	"testing"

	"controlplagas/errores"
	"controlplagas/servicios"
)

func nuevoConDatos(t *testing.T) *Sistema {
	t.Helper()
	s := Nuevo(nil)
	t.Cleanup(s.Cerrar)
	if err := s.CargarDatosDeEjemplo(); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestProgramarServicioVerificaClienteYTecnico(t *testing.T) {
	s := nuevoConDatos(t)
	_, err := s.ProgramarServicio(servicios.Datos{IDCliente: 99, Tipo: "rastreros", Fecha: "2026-12-20", AreaM2: 50})
	if !errors.Is(err, errores.ErrNoEncontrado) {
		t.Errorf("cliente inexistente: se esperaba no encontrado, se obtuvo %v", err)
	}
	// El técnico #2 es de roedores: no puede atender rastreros.
	_, err = s.ProgramarServicio(servicios.Datos{IDCliente: 1, Tipo: "rastreros", Fecha: "2026-12-20", AreaM2: 50, IDTecnico: 2})
	if !errors.Is(err, errores.ErrConflicto) {
		t.Errorf("técnico sin la especialidad: se esperaba conflicto, se obtuvo %v", err)
	}
	// El técnico #3 es general: puede atender cualquiera.
	if _, err := s.ProgramarServicio(servicios.Datos{IDCliente: 1, Tipo: "voladores", Fecha: "2026-12-20", AreaM2: 50, IDTecnico: 3}); err != nil {
		t.Errorf("técnico general: %v", err)
	}
}

func TestEliminarClienteConServiciosPendientes(t *testing.T) {
	s := nuevoConDatos(t)
	if err := s.EliminarCliente(4); !errors.Is(err, errores.ErrConflicto) {
		t.Errorf("se esperaba conflicto, se obtuvo %v", err)
	}
	if _, err := s.Servicios.CambiarEstado(4, "cancelado"); err != nil {
		t.Fatal(err)
	}
	if err := s.EliminarCliente(4); err != nil {
		t.Errorf("después de cancelar el servicio: %v", err)
	}
}

// TestIndicadores comprueba el cálculo concurrente con goroutines y canal.
func TestIndicadores(t *testing.T) {
	s := nuevoConDatos(t)
	ind := s.CalcularIndicadores()
	if ind.Clientes != 4 || ind.TecnicosActivos != 3 {
		t.Errorf("clientes %d técnicos %d", ind.Clientes, ind.TecnicosActivos)
	}
	if ind.ServiciosPorEstado["finalizado"] != 2 || ind.ServiciosPorEstado["programado"] != 2 {
		t.Errorf("servicios por estado: %v", ind.ServiciosPorEstado)
	}
	if ind.IngresosFinalizados != 666 { // 144 (rastreros 180 m²) + 522 (roedores 1200 m²)
		t.Errorf("ingresos finalizados %.2f", ind.IngresosFinalizados)
	}
	if ind.ProductosPorReponer != 1 || ind.InformesPendientes != 1 {
		t.Errorf("por reponer %d, informes pendientes %d", ind.ProductosPorReponer, ind.InformesPendientes)
	}
}

// TestMonitorDeAlertas comprueba que la goroutine monitor guarda las alertas.
func TestMonitorDeAlertas(t *testing.T) {
	s := nuevoConDatos(t)
	antes := len(s.HistorialAlertas())
	if _, err := s.Productos.Consumir(3, 1.6); err != nil { // cebo: 2 → 0.4, mínimo 0.5
		t.Fatal(err)
	}
	s.EsperarAlertas()
	alertas := s.HistorialAlertas()
	if len(alertas) != antes+1 || alertas[0].IDProducto != 3 {
		t.Fatalf("historial: %+v", alertas)
	}
}
