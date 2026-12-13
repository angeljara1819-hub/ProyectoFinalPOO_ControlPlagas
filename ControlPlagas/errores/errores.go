// Package errores define los errores propios del sistema PlagaControl.
//
// Todos los paquetes devuelven estos tipos de error. Así el menú de consola
// puede mostrar un mensaje claro y el servidor web puede elegir el código
// HTTP correcto (400, 404 o 409) con errors.Is y errors.As, sin comparar
// textos.
package errores

import (
	"errors"
	"fmt"
)

// Errores base. Se comparan con errors.Is.
var (
	// ErrNoEncontrado indica que el ID no corresponde a ningún registro.
	ErrNoEncontrado = errors.New("registro no encontrado")
	// ErrConflicto indica que la operación choca con el estado actual de los
	// datos: un RUC repetido, stock insuficiente, una transición no permitida…
	ErrConflicto = errors.New("operación no permitida en el estado actual")
)

// ErrorValidacion indica que un dato de entrada no es válido.
// Guarda el campo para que el usuario sepa qué corregir.
type ErrorValidacion struct {
	Campo   string
	Mensaje string
}

// Error cumple la interfaz error de Go.
func (e *ErrorValidacion) Error() string {
	return fmt.Sprintf("%s: %s", e.Campo, e.Mensaje)
}

// Validacion crea un ErrorValidacion para el campo indicado.
func Validacion(campo, mensaje string) error {
	return &ErrorValidacion{Campo: campo, Mensaje: mensaje}
}

// ErrorNoEncontrado indica qué entidad y qué ID no se encontraron.
type ErrorNoEncontrado struct {
	Entidad string
	ID      int
}

func (e *ErrorNoEncontrado) Error() string {
	return fmt.Sprintf("%s #%d no encontrado", e.Entidad, e.ID)
}

// Is permite que errors.Is(err, ErrNoEncontrado) sea verdadero.
func (e *ErrorNoEncontrado) Is(objetivo error) bool {
	return objetivo == ErrNoEncontrado
}

// NoEncontrado crea un ErrorNoEncontrado.
func NoEncontrado(entidad string, id int) error {
	return &ErrorNoEncontrado{Entidad: entidad, ID: id}
}

// ErrorConflicto describe por qué no se puede hacer la operación.
type ErrorConflicto struct {
	Mensaje string
}

func (e *ErrorConflicto) Error() string { return e.Mensaje }

// Is permite que errors.Is(err, ErrConflicto) sea verdadero.
func (e *ErrorConflicto) Is(objetivo error) bool {
	return objetivo == ErrConflicto
}

// Conflicto crea un ErrorConflicto con un mensaje con formato.
func Conflicto(formato string, args ...any) error {
	return &ErrorConflicto{Mensaje: fmt.Sprintf(formato, args...)}
}
