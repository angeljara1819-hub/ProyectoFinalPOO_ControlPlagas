package tecnicos

import (
	"errors"
	"testing"

	"controlplagas/errores"
)

func TestRegistrarTecnico(t *testing.T) {
	r := NuevoRepositorio()
	casos := []struct {
		nombre string
		datos  Datos
		valido bool
	}{
		{"válido", Datos{Nombre: "Luis Paredes", Cedula: "1718293045", Especialidad: "Rastreros"}, true},
		{"cédula corta", Datos{Nombre: "Ana", Cedula: "17182", Especialidad: "roedores"}, false},
		{"especialidad inválida", Datos{Nombre: "Ana", Cedula: "1700000001", Especialidad: "termitas"}, false},
		{"nombre vacío", Datos{Nombre: "", Cedula: "1700000002", Especialidad: "general"}, false},
	}
	for _, c := range casos {
		_, err := r.Registrar(c.datos)
		if c.valido != (err == nil) {
			t.Errorf("%s: err=%v", c.nombre, err)
		}
	}
	if _, err := r.Registrar(casos[0].datos); !errors.Is(err, errores.ErrConflicto) {
		t.Errorf("cédula repetida: se esperaba conflicto, se obtuvo %v", err)
	}
}

func TestEspecialidadYEstado(t *testing.T) {
	r := NuevoRepositorio()
	tec, _ := r.Registrar(Datos{Nombre: "Andrea", Cedula: "1723456789", Especialidad: "roedores"})
	if !tec.PuedeAtender("roedores") || tec.PuedeAtender("rastreros") {
		t.Error("PuedeAtender no respeta la especialidad")
	}
	tec, _ = r.CambiarEstado(tec.ID(), false)
	if tec.PuedeAtender("roedores") || len(r.Listar(true)) != 0 || len(r.Listar(false)) != 1 {
		t.Error("un técnico inactivo no debe atender ni aparecer como activo")
	}
	if _, err := r.Obtener(42); !errors.Is(err, errores.ErrNoEncontrado) {
		t.Errorf("se esperaba no encontrado, se obtuvo %v", err)
	}
}
