package servicios

import (
	"errors"
	"testing"

	"controlplagas/errores"
)

// TestCalcularCosto prueba el polimorfismo: los tres tipos se usan a través
// de la interfaz TipoServicio, pero cada uno calcula el costo a su manera.
func TestCalcularCosto(t *testing.T) {
	casos := []struct {
		tipo  string
		m2    float64
		costo float64
	}{
		{"rastreros", 100, 80},           // 100 × 0.80
		{"rastreros", 10, CostoMinimo},   // 8 < mínimo
		{"voladores", 200, 144},          // 200 × 0.60 + 2 trampas × 12
		{"roedores", 1200, 522},          // 1200 × 0.40 + 12 estaciones × 3.50
		{"roedores", 100, 54},            // 40 + 4 estaciones mínimas × 3.50
		{"Control de ROEDORES", 100, 54}, // acepta el nombre completo
	}
	for _, c := range casos {
		tipo, costo, err := Cotizar(c.tipo, c.m2)
		if err != nil {
			t.Fatalf("Cotizar(%q, %v): %v", c.tipo, c.m2, err)
		}
		if costo != c.costo {
			t.Errorf("%s %v m²: costo %.2f, se esperaba %.2f", tipo.Nombre(), c.m2, costo, c.costo)
		}
	}
}

func TestTiposCumplenLaInterfaz(t *testing.T) {
	var _ TipoServicio = ControlRastreros{}
	var _ TipoServicio = ControlVoladores{}
	var _ TipoServicio = ControlRoedores{}
	if len(Tipos()) != 3 {
		t.Fatalf("se esperaban 3 tipos, hay %d", len(Tipos()))
	}
	if _, err := BuscarTipo("termitas"); err == nil {
		t.Error("BuscarTipo aceptó un tipo que no existe")
	}
	if _, _, err := Cotizar("rastreros", -5); err == nil {
		t.Error("Cotizar aceptó un área negativa")
	}
}

// TestCicloDeEstados recorre las transiciones válidas e inválidas.
func TestCicloDeEstados(t *testing.T) {
	r := NuevoRepositorio()
	o, err := r.Registrar(Datos{IDCliente: 1, Tipo: "rastreros", Fecha: "2026-12-14", AreaM2: 50})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.CambiarEstado(o.ID(), "en curso"); !errors.Is(err, errores.ErrConflicto) {
		t.Errorf("iniciar sin técnico: se esperaba conflicto, se obtuvo %v", err)
	}
	if _, err := r.AsignarTecnico(o.ID(), 2); err != nil {
		t.Fatal(err)
	}
	if _, err := r.CambiarEstado(o.ID(), "finalizado"); err == nil {
		t.Error("se permitió pasar de programado a finalizado")
	}
	for _, e := range []string{"en curso", "finalizado"} {
		if _, err := r.CambiarEstado(o.ID(), e); err != nil {
			t.Fatalf("pasar a %s: %v", e, err)
		}
	}
	if _, err := r.AsignarTecnico(o.ID(), 3); err == nil {
		t.Error("se cambió el técnico de un servicio finalizado")
	}
	if got, _ := r.Obtener(o.ID()); got.Estado() != Finalizado || got.IDTecnico() != 2 {
		t.Errorf("estado final %s, técnico %d", got.Estado(), got.IDTecnico())
	}
}

func TestFechaInvalida(t *testing.T) {
	_, err := NuevaOrden(Datos{IDCliente: 1, Tipo: "rastreros", Fecha: "14/12/2026", AreaM2: 50})
	var ev *errores.ErrorValidacion
	if !errors.As(err, &ev) || ev.Campo != "fecha" {
		t.Errorf("se esperaba error en fecha, se obtuvo %v", err)
	}
}
