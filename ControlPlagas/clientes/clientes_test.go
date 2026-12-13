package clientes

import (
	"errors"
	"testing"

	"controlplagas/errores"
)

func datosValidos() Datos {
	return Datos{Nombre: "Panadería El Trigal", RUC: "1790012345001", Telefono: "022456789", Direccion: "Av. América", Tipo: "comercial"}
}

// TestNuevoCliente prueba el constructor con datos válidos e inválidos
// (prueba de tabla: cada fila es un caso).
func TestNuevoCliente(t *testing.T) {
	casos := []struct {
		nombre     string
		cambiar    func(*Datos)
		campoError string // vacío = debe funcionar
	}{
		{"datos válidos", func(d *Datos) {}, ""},
		{"nombre vacío", func(d *Datos) { d.Nombre = "  " }, "nombre"},
		{"RUC corto", func(d *Datos) { d.RUC = "17900" }, "RUC"},
		{"RUC con letras", func(d *Datos) { d.RUC = "17900123450AB" }, "RUC"},
		{"teléfono inválido", func(d *Datos) { d.Telefono = "123" }, "teléfono"},
		{"tipo inválido", func(d *Datos) { d.Tipo = "gubernamental" }, "tipo"},
		{"tipo con mayúsculas", func(d *Datos) { d.Tipo = " Industrial " }, ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d := datosValidos()
			c.cambiar(&d)
			_, err := NuevoCliente(d)
			if c.campoError == "" {
				if err != nil {
					t.Fatalf("se esperaba éxito y hubo error: %v", err)
				}
				return
			}
			var ev *errores.ErrorValidacion
			if !errors.As(err, &ev) || ev.Campo != c.campoError {
				t.Fatalf("se esperaba error de validación en %q, se obtuvo %v", c.campoError, err)
			}
		})
	}
}

// TestSetterNoCambiaSiEsInvalido comprueba la encapsulación: un setter con
// un dato inválido no modifica el cliente.
func TestSetterNoCambiaSiEsInvalido(t *testing.T) {
	c, _ := NuevoCliente(datosValidos())
	if err := c.SetTelefono("abc"); err == nil {
		t.Fatal("SetTelefono aceptó un teléfono inválido")
	}
	if c.Telefono() != "022456789" {
		t.Errorf("el teléfono cambió a %q", c.Telefono())
	}
}

func TestRepositorio(t *testing.T) {
	r := NuevoRepositorio()
	c, err := r.Registrar(datosValidos())
	if err != nil || c.ID() != 1 {
		t.Fatalf("Registrar: id=%d err=%v", c.ID(), err)
	}
	if _, err := r.Registrar(datosValidos()); !errors.Is(err, errores.ErrConflicto) {
		t.Errorf("RUC repetido: se esperaba ErrConflicto, se obtuvo %v", err)
	}
	if _, err := r.Obtener(99); !errors.Is(err, errores.ErrNoEncontrado) {
		t.Errorf("Obtener(99): se esperaba ErrNoEncontrado, se obtuvo %v", err)
	}
	if _, err := r.ActualizarContacto(1, "0991112233", ""); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.Obtener(1); got.Telefono() != "0991112233" || got.Direccion() != "Av. América" {
		t.Errorf("ActualizarContacto dejó %q / %q", got.Telefono(), got.Direccion())
	}
	lista, _ := r.Listar("residencial")
	if len(lista) != 0 {
		t.Errorf("Listar(residencial) devolvió %d clientes", len(lista))
	}
	if err := r.Eliminar(1); err != nil || r.Total() != 0 {
		t.Errorf("Eliminar: err=%v total=%d", err, r.Total())
	}
}
