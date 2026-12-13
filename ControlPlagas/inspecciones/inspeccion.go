// Package inspecciones gestiona las visitas de inspección a los clientes y
// los informes técnicos que se les entregan después de cada visita.
//
// Ciclo de una inspección: se programa con fecha de visita, se registra su
// resultado (conforme o no conforme) y se registra la entrega del informe
// técnico, que debe hacerse dentro del plazo (PlazoInformeDias).
package inspecciones

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"controlplagas/errores"
	"controlplagas/validar"
)

// Estados de una inspección.
const (
	Programada = "programada"
	Realizada  = "realizada"
)

// PlazoInformeDias son los días para entregar el informe desde la visita.
const PlazoInformeDias = 5

// Inspeccion es una visita de inspección. Sus campos son privados.
type Inspeccion struct {
	id           int
	idCliente    int
	fechaVisita  string
	estado       string
	conforme     bool
	hallazgos    string
	fechaInforme string // vacío = informe todavía no entregado
}

// Datos son los datos para programar una inspección (POST /api/inspecciones).
type Datos struct {
	IDCliente   int    `json:"id_cliente"`
	FechaVisita string `json:"fecha_visita"`
}

// Resultado es lo que se registra después de la visita
// (PUT /api/inspecciones/{id}/resultado).
type Resultado struct {
	Conforme  bool   `json:"conforme"`
	Hallazgos string `json:"hallazgos"`
}

// NuevaInspeccion es el constructor.
func NuevaInspeccion(d Datos) (*Inspeccion, error) {
	if d.IDCliente <= 0 {
		return nil, errores.Validacion("id_cliente", "es obligatorio")
	}
	fecha, _, err := validar.Fecha("fecha_visita", d.FechaVisita)
	if err != nil {
		return nil, err
	}
	return &Inspeccion{idCliente: d.IDCliente, fechaVisita: fecha, estado: Programada}, nil
}

// Getters.
func (i Inspeccion) ID() int              { return i.id }
func (i Inspeccion) IDCliente() int       { return i.idCliente }
func (i Inspeccion) FechaVisita() string  { return i.fechaVisita }
func (i Inspeccion) Estado() string       { return i.estado }
func (i Inspeccion) Conforme() bool       { return i.conforme }
func (i Inspeccion) Hallazgos() string    { return i.hallazgos }
func (i Inspeccion) FechaInforme() string { return i.fechaInforme }

// RegistrarResultado marca la inspección como realizada. Si no es conforme,
// los hallazgos son obligatorios.
func (i *Inspeccion) RegistrarResultado(r Resultado) error {
	if i.estado != Programada {
		return errores.Conflicto("la inspección #%d ya tiene un resultado registrado", i.id)
	}
	if !r.Conforme {
		h, err := validar.Obligatorio("hallazgos", r.Hallazgos)
		if err != nil {
			return errores.Validacion("hallazgos", "una inspección no conforme debe describir los hallazgos")
		}
		r.Hallazgos = h
	}
	i.conforme, i.hallazgos, i.estado = r.Conforme, r.Hallazgos, Realizada
	return nil
}

// RegistrarEntregaInforme registra la fecha de entrega del informe técnico.
// No puede ser anterior a la visita ni registrarse dos veces.
func (i *Inspeccion) RegistrarEntregaInforme(fechaEntrega string) error {
	if i.estado != Realizada {
		return errores.Conflicto("primero registre el resultado de la inspección #%d", i.id)
	}
	if i.fechaInforme != "" {
		return errores.Conflicto("el informe ya se entregó el %s", i.fechaInforme)
	}
	fecha, entrega, err := validar.Fecha("fecha_entrega", fechaEntrega)
	if err != nil {
		return err
	}
	visita, _ := time.Parse(validar.FormatoFecha, i.fechaVisita)
	if entrega.Before(visita) {
		return errores.Validacion("fecha_entrega", "no puede ser anterior a la visita")
	}
	i.fechaInforme = fecha
	return nil
}

// FechaLimite devuelve la fecha máxima para entregar el informe.
func (i Inspeccion) FechaLimite() string {
	visita, _ := time.Parse(validar.FormatoFecha, i.fechaVisita)
	return visita.AddDate(0, 0, PlazoInformeDias).Format(validar.FormatoFecha)
}

// InformeATiempo indica si el informe se entregó hasta la fecha límite.
// Las fechas AAAA-MM-DD se pueden comparar como texto.
func (i Inspeccion) InformeATiempo() bool {
	return i.fechaInforme != "" && i.fechaInforme <= i.FechaLimite()
}

// InformePendiente indica si la visita se hizo y falta entregar el informe.
func (i Inspeccion) InformePendiente() bool {
	return i.estado == Realizada && i.fechaInforme == ""
}

func (i Inspeccion) String() string {
	linea := fmt.Sprintf("#%d visita %s | cliente #%d | %s", i.id, i.fechaVisita, i.idCliente, i.estado)
	if i.estado == Programada {
		return linea
	}
	if i.conforme {
		linea += " | conforme"
	} else {
		linea += " | NO conforme: " + i.hallazgos
	}
	switch {
	case i.fechaInforme == "":
		linea += " | informe PENDIENTE, límite " + i.FechaLimite()
	case i.InformeATiempo():
		linea += " | informe entregado " + i.fechaInforme + " (a tiempo)"
	default:
		linea += " | informe entregado " + i.fechaInforme + " (fuera de plazo)"
	}
	return linea
}

// MarshalJSON publica la inspección con su plazo e indicadores.
func (i Inspeccion) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ID             int    `json:"id"`
		IDCliente      int    `json:"id_cliente"`
		FechaVisita    string `json:"fecha_visita"`
		Estado         string `json:"estado"`
		Conforme       *bool  `json:"conforme,omitempty"`
		Hallazgos      string `json:"hallazgos,omitempty"`
		FechaLimite    string `json:"fecha_limite_informe"`
		FechaInforme   string `json:"fecha_informe,omitempty"`
		InformeATiempo *bool  `json:"informe_a_tiempo,omitempty"`
	}{
		ID: i.id, IDCliente: i.idCliente, FechaVisita: i.fechaVisita, Estado: i.estado,
		Conforme: siRealizada(i, i.conforme), Hallazgos: i.hallazgos,
		FechaLimite: i.FechaLimite(), FechaInforme: i.fechaInforme,
		InformeATiempo: siEntregado(i),
	})
}

// siRealizada devuelve nil mientras la inspección no se ha hecho, para que el
// JSON no muestre "conforme": false antes de la visita.
func siRealizada(i Inspeccion, v bool) *bool {
	if i.estado != Realizada {
		return nil
	}
	return &v
}

func siEntregado(i Inspeccion) *bool {
	if i.fechaInforme == "" {
		return nil
	}
	v := i.InformeATiempo()
	return &v
}

// ---------- Repositorio ----------

// Repositorio guarda las inspecciones en memoria, protegido con un mutex.
type Repositorio struct {
	mu           sync.RWMutex
	inspecciones map[int]*Inspeccion
	siguienteID  int
}

// NuevoRepositorio crea un repositorio vacío.
func NuevoRepositorio() *Repositorio {
	return &Repositorio{inspecciones: map[int]*Inspeccion{}, siguienteID: 1}
}

// Programar crea una inspección. Que el cliente exista lo verifica sistema.
func (r *Repositorio) Programar(d Datos) (Inspeccion, error) {
	i, err := NuevaInspeccion(d)
	if err != nil {
		return Inspeccion{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	i.id = r.siguienteID
	r.siguienteID++
	r.inspecciones[i.id] = i
	return *i, nil
}

// Obtener devuelve una copia de la inspección.
func (r *Repositorio) Obtener(id int) (Inspeccion, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	i, ok := r.inspecciones[id]
	if !ok {
		return Inspeccion{}, errores.NoEncontrado("inspección", id)
	}
	return *i, nil
}

// RegistrarResultado registra el resultado de la visita.
func (r *Repositorio) RegistrarResultado(id int, res Resultado) (Inspeccion, error) {
	return r.modificar(id, func(i *Inspeccion) error { return i.RegistrarResultado(res) })
}

// RegistrarEntregaInforme registra la entrega del informe técnico.
func (r *Repositorio) RegistrarEntregaInforme(id int, fecha string) (Inspeccion, error) {
	return r.modificar(id, func(i *Inspeccion) error { return i.RegistrarEntregaInforme(fecha) })
}

func (r *Repositorio) modificar(id int, cambio func(*Inspeccion) error) (Inspeccion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	i, ok := r.inspecciones[id]
	if !ok {
		return Inspeccion{}, errores.NoEncontrado("inspección", id)
	}
	copia := *i
	copia.id = id
	if err := cambio(&copia); err != nil {
		return Inspeccion{}, err
	}
	*i = copia
	return copia, nil
}

// Filtro selecciona inspecciones al listar. Los campos vacíos no filtran.
type Filtro struct {
	Fecha       string
	IDCliente   int
	Pendientes  bool // solo informes pendientes
	NoConformes bool // solo no conformes
}

// Listar devuelve las inspecciones que cumplen el filtro, ordenadas por ID.
func (r *Repositorio) Listar(f Filtro) []Inspeccion {
	r.mu.RLock()
	defer r.mu.RUnlock()
	lista := make([]Inspeccion, 0)
	for _, i := range r.inspecciones {
		if (f.Fecha == "" || i.fechaVisita == f.Fecha) &&
			(f.IDCliente == 0 || i.idCliente == f.IDCliente) &&
			(!f.Pendientes || i.InformePendiente()) &&
			(!f.NoConformes || (i.estado == Realizada && !i.conforme)) {
			lista = append(lista, *i)
		}
	}
	sort.Slice(lista, func(a, b int) bool { return lista[a].id < lista[b].id })
	return lista
}

// Cumplimiento devuelve, para un cliente (o todos con idCliente 0):
// el porcentaje de inspecciones conformes y el de informes entregados a tiempo.
func (r *Repositorio) Cumplimiento(idCliente int) (calidad, informes float64) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	realizadas, conformes, aTiempo := 0, 0, 0
	for _, i := range r.inspecciones {
		if i.estado != Realizada || (idCliente != 0 && i.idCliente != idCliente) {
			continue
		}
		realizadas++
		if i.conforme {
			conformes++
		}
		if i.InformeATiempo() {
			aTiempo++
		}
	}
	return porcentaje(conformes, realizadas), porcentaje(aTiempo, realizadas)
}

func porcentaje(parte, total int) float64 {
	if total == 0 {
		return 0
	}
	return math.Round(float64(parte)/float64(total)*1000) / 10 // un decimal
}
