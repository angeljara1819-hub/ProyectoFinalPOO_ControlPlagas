// Package validar reúne las validaciones de datos de entrada que comparten
// todos los módulos: textos obligatorios, números de identificación y fechas.
//
// Validar cada dato antes de guardarlo es la primera línea de defensa del
// sistema: ningún dato llega a un struct sin pasar por aquí.
package validar

import (
	"strconv"
	"strings"
	"time"

	"controlplagas/errores"
)

// FormatoFecha es el formato de fecha de todo el sistema (AAAA-MM-DD).
const FormatoFecha = "2006-01-02"

// LargoMaximoTexto limita los textos libres para no guardar datos enormes.
const LargoMaximoTexto = 200

// Obligatorio quita los espacios del texto y comprueba que no quede vacío
// ni supere el largo máximo.
func Obligatorio(campo, texto string) (string, error) {
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return "", errores.Validacion(campo, "es obligatorio")
	}
	if len([]rune(texto)) > LargoMaximoTexto {
		return "", errores.Validacion(campo, "es demasiado largo")
	}
	return texto, nil
}

// Digitos comprueba que el texto tenga exactamente n dígitos (cédula, RUC).
func Digitos(campo, texto string, n int) (string, error) {
	texto = strings.TrimSpace(texto)
	if len(texto) != n || strings.Trim(texto, "0123456789") != "" {
		return "", errores.Validacion(campo, "debe tener "+strconv.Itoa(n)+" dígitos")
	}
	return texto, nil
}

// Telefono acepta números de 9 dígitos (fijo con código de provincia, como
// 022456789) o de 10 dígitos (celular, como 0998765432).
func Telefono(texto string) (string, error) {
	texto = strings.TrimSpace(texto)
	if (len(texto) != 9 && len(texto) != 10) || strings.Trim(texto, "0123456789") != "" {
		return "", errores.Validacion("teléfono", "debe tener 9 o 10 dígitos")
	}
	return texto, nil
}

// Fecha comprueba que el texto sea una fecha real en formato AAAA-MM-DD.
func Fecha(campo, texto string) (string, time.Time, error) {
	texto = strings.TrimSpace(texto)
	t, err := time.Parse(FormatoFecha, texto)
	if err != nil {
		return "", time.Time{}, errores.Validacion(campo, "debe ser una fecha AAAA-MM-DD")
	}
	return texto, t, nil
}
