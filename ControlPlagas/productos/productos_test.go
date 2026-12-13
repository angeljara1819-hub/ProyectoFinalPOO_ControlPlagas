package productos

import (
	"errors"
	"sync"
	"testing"
	"time"

	"controlplagas/errores"
)

func nuevo(t *testing.T, r *Repositorio, stock, minimo float64) Producto {
	t.Helper()
	p, err := r.Registrar(Datos{Nombre: "Insecticida", RegistroSanitario: "REG-1", Unidad: "litros", StockInicial: stock, StockMinimo: minimo})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestConsumoInsuficiente(t *testing.T) {
	r := NuevoRepositorio(5)
	p := nuevo(t, r, 2, 1)
	if _, err := r.Consumir(p.ID(), 3); !errors.Is(err, errores.ErrConflicto) {
		t.Errorf("se esperaba stock insuficiente, se obtuvo %v", err)
	}
	if got, _ := r.Obtener(p.ID()); got.Stock() != 2 {
		t.Errorf("el stock cambió a %.2f después de un consumo rechazado", got.Stock())
	}
	if _, err := r.Consumir(p.ID(), -1); err == nil {
		t.Error("se aceptó un consumo negativo")
	}
}

// TestAlertaPorCanal comprueba que al bajar del mínimo llega una alerta por el canal.
func TestAlertaPorCanal(t *testing.T) {
	r := NuevoRepositorio(5)
	p := nuevo(t, r, 10, 4)
	if _, err := r.Consumir(p.ID(), 5); err != nil { // queda 5: sin alerta
		t.Fatal(err)
	}
	if _, err := r.Consumir(p.ID(), 2); err != nil { // queda 3: alerta
		t.Fatal(err)
	}
	select {
	case a := <-r.Alertas():
		if a.IDProducto != p.ID() || a.Stock != 3 || a.Nivel != NivelReponer {
			t.Errorf("alerta inesperada: %+v", a)
		}
	case <-time.After(time.Second):
		t.Fatal("no llegó la alerta")
	}
	if len(r.Alertas()) != 0 {
		t.Error("llegaron alertas de más")
	}
}

// TestConsumosConcurrentes lanza 100 goroutines que consumen a la vez. Gracias
// al mutex el stock final es exacto. Ejecutar con: go test -race ./...
func TestConsumosConcurrentes(t *testing.T) {
	r := NuevoRepositorio(200)
	p := nuevo(t, r, 100, 0)
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.Consumir(p.ID(), 0.5)
		}()
	}
	wg.Wait()
	if got, _ := r.Obtener(p.ID()); got.Stock() != 50 {
		t.Errorf("stock final %.3f, se esperaba 50", got.Stock())
	}
}

func TestRegistroRepetido(t *testing.T) {
	r := NuevoRepositorio(1)
	nuevo(t, r, 1, 0)
	_, err := r.Registrar(Datos{Nombre: "Otro", RegistroSanitario: "reg-1", Unidad: "kg"})
	if !errors.Is(err, errores.ErrConflicto) {
		t.Errorf("registro sanitario repetido: se esperaba conflicto, se obtuvo %v", err)
	}
}
