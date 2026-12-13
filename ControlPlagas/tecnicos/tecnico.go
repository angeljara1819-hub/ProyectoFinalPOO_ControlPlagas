// Package tecnicos gestiona al personal técnico que ejecuta los servicios.
//
// Igual que en clientes, el struct Tecnico tiene campos privados y solo se
// modifica con métodos que validan los datos (encapsulación).
package tecnicos

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"

	"controlplagas/errores"
	"controlplagas/validar"
)

// Especialidades que puede tener un técnico. Coinciden con los tipos de
// servicio; "general" puede atender cualquiera.
var especialidades = map[string]bool{
	"rastreros": true, "voladores": true, "roedores": true, "general": true,
}

// Tecnico es un técnico de campo.
type Tecnico struct {
	id           int
	nombre       string
	cedula       string
	especialidad string
	activo       bool
}

// Datos son los datos para registrar un técnico (JSON de POST /api/tecnicos).
type Datos struct {
	Nombre       string `json:"nombre"`
	Cedula       string `json:"cedula"`
	Especialidad string `json:"especialidad"`
}

// NuevoTecnico es el constructor: valida los datos y crea el técnico activo.
func NuevoTecnico(d Datos) (*Tecnico, error) {
	nombre, err := validar.Obligatorio("nombre", d.Nombre)
	if err != nil {
		return nil, err
	}
	cedula, err := validar.Digitos("cédula", d.Cedula, 10)
	if err != nil {
		return nil, err
	}
	t := &Tecnico{nombre: nombre, cedula: cedula, activo: true}
	if err := t.SetEspecialidad(d.Especialidad); err != nil {
		return nil, err
	}
	return t, nil
}

// Getters.
func (t Tecnico) ID() int              { return t.id }
func (t Tecnico) Nombre() string       { return t.nombre }
func (t Tecnico) Cedula() string       { return t.cedula }
func (t Tecnico) Especialidad() string { return t.especialidad }
func (t Tecnico) Activo() bool         { return t.activo }

// SetEspecialidad cambia la especialidad si es una de las permitidas.
func (t *Tecnico) SetEspecialidad(especialidad string) error {
	e := strings.ToLower(strings.TrimSpace(especialidad))
	if !especialidades[e] {
		return errores.Validacion("especialidad", "use rastreros, voladores, roedores o general")
	}
	t.especialidad = e
	return nil
}

// PuedeAtender indica si el técnico puede ejecutar un servicio de ese tipo.
func (t Tecnico) PuedeAtender(tipoServicio string) bool {
	return t.activo && (t.especialidad == "general" || t.especialidad == tipoServicio)
}

func (t Tecnico) String() string {
	estado := "activo"
	if !t.activo {
		estado = "inactivo"
	}
	return fmt.Sprintf("#%d %s | CI %s | %s | %s", t.id, t.nombre, t.cedula, t.especialidad, estado)
}

// MarshalJSON publica los campos privados en JSON.
func (t Tecnico) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ID           int    `json:"id"`
		Nombre       string `json:"nombre"`
		Cedula       string `json:"cedula"`
		Especialidad string `json:"especialidad"`
		Activo       bool   `json:"activo"`
	}{t.id, t.nombre, t.cedula, t.especialidad, t.activo})
}

// ---------- Repositorio ----------

// Repositorio guarda los técnicos en memoria, protegido con un mutex.
type Repositorio struct {
	mu          sync.RWMutex
	tecnicos    map[int]*Tecnico
	siguienteID int
}

// NuevoRepositorio crea un repositorio vacío.
func NuevoRepositorio() *Repositorio {
	return &Repositorio{tecnicos: map[int]*Tecnico{}, siguienteID: 1}
}

// Registrar crea un técnico nuevo; la cédula no puede repetirse.
func (r *Repositorio) Registrar(d Datos) (Tecnico, error) {
	t, err := NuevoTecnico(d)
	if err != nil {
		return Tecnico{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, otro := range r.tecnicos {
		if otro.cedula == t.cedula {
			return Tecnico{}, errores.Conflicto("la cédula %s ya está registrada (técnico #%d)", t.cedula, otro.id)
		}
	}
	t.id = r.siguienteID
	r.siguienteID++
	r.tecnicos[t.id] = t
	return *t, nil
}

// Obtener devuelve una copia del técnico.
func (r *Repositorio) Obtener(id int) (Tecnico, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.tecnicos[id]
	if !ok {
		return Tecnico{}, errores.NoEncontrado("técnico", id)
	}
	return *t, nil
}

// CambiarEstado activa o desactiva al técnico (por ejemplo, por vacaciones).
func (r *Repositorio) CambiarEstado(id int, activo bool) (Tecnico, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tecnicos[id]
	if !ok {
		return Tecnico{}, errores.NoEncontrado("técnico", id)
	}
	t.activo = activo
	return *t, nil
}

// Listar devuelve los técnicos ordenados por ID; con soloActivos=true omite
// los inactivos.
func (r *Repositorio) Listar(soloActivos bool) []Tecnico {
	r.mu.RLock()
	defer r.mu.RUnlock()
	lista := make([]Tecnico, 0, len(r.tecnicos))
	for _, t := range r.tecnicos {
		if !soloActivos || t.activo {
			lista = append(lista, *t)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].id < lista[j].id })
	return lista
}
