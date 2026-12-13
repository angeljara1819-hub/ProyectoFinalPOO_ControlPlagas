package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"controlplagas/errores"
)

// tamanoMaximoCuerpo limita el JSON que acepta el servidor (64 KB).
const tamanoMaximoCuerpo = 64 << 10

// respuestaError es el JSON que se devuelve cuando algo falla.
type respuestaError struct {
	Error string `json:"error"`
	Campo string `json:"campo,omitempty"`
}

// responderJSON serializa el valor con json.Marshal y lo envía con el código indicado.
func responderJSON(w http.ResponseWriter, codigo int, valor any) {
	datos, err := json.MarshalIndent(valor, "", "  ")
	if err != nil {
		http.Error(w, `{"error":"no se pudo generar la respuesta"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	w.Write(append(datos, '\n'))
}

// responderError elige el código HTTP según el tipo de error:
// 400 dato inválido, 404 no encontrado, 409 conflicto, 500 lo demás.
func responderError(w http.ResponseWriter, err error) {
	var validacion *errores.ErrorValidacion
	switch {
	case errors.As(err, &validacion):
		responderJSON(w, http.StatusBadRequest, respuestaError{Error: err.Error(), Campo: validacion.Campo})
	case errors.Is(err, errores.ErrNoEncontrado):
		responderJSON(w, http.StatusNotFound, respuestaError{Error: err.Error()})
	case errors.Is(err, errores.ErrConflicto):
		responderJSON(w, http.StatusConflict, respuestaError{Error: err.Error()})
	default:
		responderJSON(w, http.StatusInternalServerError, respuestaError{Error: "error interno del servidor"})
	}
}

// leerJSON deserializa el cuerpo de la petición en destino. Rechaza cuerpos
// demasiado grandes, campos desconocidos y JSON con basura al final.
func leerJSON(w http.ResponseWriter, r *http.Request, destino any) error {
	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
		return errores.Validacion("Content-Type", "envíe application/json")
	}
	r.Body = http.MaxBytesReader(w, r.Body, tamanoMaximoCuerpo)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return errores.Validacion("cuerpo", "supera el tamaño máximo")
		}
		return errores.Validacion("cuerpo", "JSON no válido: "+limpiar(err.Error()))
	}
	if dec.More() {
		return errores.Validacion("cuerpo", "envíe un solo objeto JSON")
	}
	return nil
}

// limpiar quita el prefijo "json: " de los errores de encoding/json.
func limpiar(mensaje string) string { return strings.TrimPrefix(mensaje, "json: ") }

// idDeRuta lee el {id} de la ruta y comprueba que sea un entero positivo.
func idDeRuta(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		return 0, errores.Validacion("id", fmt.Sprintf("%q no es un ID válido", r.PathValue("id")))
	}
	return id, nil
}

// enteroDeConsulta lee un parámetro entero opcional de la URL (?cliente=3).
func enteroDeConsulta(r *http.Request, nombre string) (int, error) {
	texto := r.URL.Query().Get(nombre)
	if texto == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(texto)
	if err != nil || n < 0 {
		return 0, errores.Validacion(nombre, "debe ser un número entero")
	}
	return n, nil
}
