package inspecciones

import (
	"testing"
)

func TestCicloDeInspeccion(t *testing.T) {
	r := NuevoRepositorio()
	i, err := r.Programar(Datos{IDCliente: 1, FechaVisita: "2026-12-01"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.RegistrarEntregaInforme(i.ID(), "2026-12-02"); err == nil {
		t.Error("se registró un informe antes del resultado")
	}
	if _, err := r.RegistrarResultado(i.ID(), Resultado{Conforme: false}); err == nil {
		t.Error("se aceptó una no conformidad sin hallazgos")
	}
	if _, err := r.RegistrarResultado(i.ID(), Resultado{Conforme: false, Hallazgos: "Cucarachas en cocina"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.RegistrarEntregaInforme(i.ID(), "2026-11-30"); err == nil {
		t.Error("se aceptó un informe anterior a la visita")
	}
	got, err := r.RegistrarEntregaInforme(i.ID(), "2026-12-06") // límite: 2026-12-06
	if err != nil {
		t.Fatal(err)
	}
	if !got.InformeATiempo() {
		t.Error("un informe entregado el día límite debe contar a tiempo")
	}
	if _, err := r.RegistrarEntregaInforme(i.ID(), "2026-12-06"); err == nil {
		t.Error("se registró dos veces el informe")
	}
}

func TestCumplimiento(t *testing.T) {
	r := NuevoRepositorio()
	casos := []struct {
		conforme bool
		informe  string
	}{
		{true, "2026-12-03"},  // a tiempo
		{false, "2026-12-10"}, // fuera de plazo
		{true, ""},            // pendiente
	}
	for _, c := range casos {
		i, _ := r.Programar(Datos{IDCliente: 7, FechaVisita: "2026-12-01"})
		r.RegistrarResultado(i.ID(), Resultado{Conforme: c.conforme, Hallazgos: "hallazgo"})
		if c.informe != "" {
			r.RegistrarEntregaInforme(i.ID(), c.informe)
		}
	}
	r.Programar(Datos{IDCliente: 7, FechaVisita: "2026-12-20"}) // aún no se hace: no cuenta

	calidad, informes := r.Cumplimiento(7)
	if calidad != 66.7 || informes != 33.3 {
		t.Errorf("calidad %.1f%% informes %.1f%%; se esperaba 66.7%% y 33.3%%", calidad, informes)
	}
	if n := len(r.Listar(Filtro{Pendientes: true})); n != 1 {
		t.Errorf("informes pendientes: %d, se esperaba 1", n)
	}
}
