package servicios

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"

	"controlplagas/errores"
	"controlplagas/validar"
)

// Estado de una orden de servicio.
type Estado string

// Estados posibles de una orden.
const (
	Programado Estado = "programado"
	EnCurso    Estado = "en curso"
	Finalizado Estado = "finalizado"
	Cancelado  Estado = "cancelado"
)

// Estados devuelve todos los estados, en orden del proceso.
func Estados() []Estado { return []Estado{Programado, EnCurso, Finalizado, Cancelado} }

// transiciones define a qué estados se puede pasar desde cada estado.
var transiciones = map[Estado][]Estado{
	Programado: {EnCurso, Cancelado},
	EnCurso:    {Finalizado},
}

// Orden es una orden de servicio. Sus campos son privados.
type Orden struct {
	id        int
	idCliente int
	tipo      TipoServicio // interfaz: puede ser cualquiera de los tres tipos
	fecha     string
	areaM2    float64
	costo     float64
	idTecnico int
	estado    Estado
}

// Datos son los datos para programar una orden (JSON de POST /api/servicios).
type Datos struct {
	IDCliente int     `json:"id_cliente"`
	Tipo      string  `json:"tipo"`
	Fecha     string  `json:"fecha"`
	AreaM2    float64 `json:"area_m2"`
	IDTecnico int     `json:"id_tecnico"`
}

// NuevaOrden es el constructor: valida el tipo, la fecha y el área, y calcula
// el costo con el método del tipo elegido (polimorfismo).
func NuevaOrden(d Datos) (*Orden, error) {
	if d.IDCliente <= 0 {
		return nil, errores.Validacion("id_cliente", "es obligatorio")
	}
	tipo, err := BuscarTipo(d.Tipo)
	if err != nil {
		return nil, err
	}
	fecha, _, err := validar.Fecha("fecha", d.Fecha)
	if err != nil {
		return nil, err
	}
	costo, err := tipo.CalcularCosto(d.AreaM2)
	if err != nil {
		return nil, err
	}
	return &Orden{
		idCliente: d.IDCliente, tipo: tipo, fecha: fecha,
		areaM2: d.AreaM2, costo: costo, estado: Programado,
	}, nil
}

// Getters.
func (o Orden) ID() int            { return o.id }
func (o Orden) IDCliente() int     { return o.idCliente }
func (o Orden) Tipo() TipoServicio { return o.tipo }
func (o Orden) Fecha() string      { return o.fecha }
func (o Orden) AreaM2() float64    { return o.areaM2 }
func (o Orden) Costo() float64     { return o.costo }
func (o Orden) IDTecnico() int     { return o.idTecnico }
func (o Orden) Estado() Estado     { return o.estado }

// AsignarTecnico asigna el técnico; solo mientras la orden está programada.
func (o *Orden) AsignarTecnico(idTecnico int) error {
	if idTecnico <= 0 {
		return errores.Validacion("id_tecnico", "no es válido")
	}
	if o.estado != Programado {
		return errores.Conflicto("no se puede asignar técnico a un servicio %s", o.estado)
	}
	o.idTecnico = idTecnico
	return nil
}

// CambiarEstado mueve la orden al estado indicado si la transición es válida:
// programado → en curso o cancelado; en curso → finalizado.
func (o *Orden) CambiarEstado(nuevo string) error {
	e := Estado(strings.ToLower(strings.TrimSpace(nuevo)))
	permitido := false
	for _, p := range transiciones[o.estado] {
		if p == e {
			permitido = true
		}
	}
	if !permitido {
		return errores.Conflicto("no se puede pasar de %q a %q", o.estado, e)
	}
	if e == EnCurso && o.idTecnico == 0 {
		return errores.Conflicto("asigne un técnico antes de iniciar el servicio")
	}
	o.estado = e
	return nil
}

func (o Orden) String() string {
	tecnico := "sin técnico"
	if o.idTecnico != 0 {
		tecnico = fmt.Sprintf("técnico #%d", o.idTecnico)
	}
	return fmt.Sprintf("#%d %s | %s | cliente #%d | %.0f m² | USD %.2f | %s | %s",
		o.id, o.fecha, o.tipo.Nombre(), o.idCliente, o.areaM2, o.costo, tecnico, o.estado)
}

// MarshalJSON publica la orden en JSON, con el tipo como objeto.
func (o Orden) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ID         int     `json:"id"`
		IDCliente  int     `json:"id_cliente"`
		Tipo       string  `json:"tipo"`
		NombreTipo string  `json:"nombre_tipo"`
		Fecha      string  `json:"fecha"`
		AreaM2     float64 `json:"area_m2"`
		Costo      float64 `json:"costo_usd"`
		IDTecnico  int     `json:"id_tecnico,omitempty"`
		Estado     Estado  `json:"estado"`
	}{o.id, o.idCliente, o.tipo.Clave(), o.tipo.Nombre(), o.fecha, o.areaM2, o.costo, o.idTecnico, o.estado})
}

// ---------- Repositorio ----------

// Repositorio guarda las órdenes en memoria, protegido con un mutex.
type Repositorio struct {
	mu          sync.RWMutex
	ordenes     map[int]*Orden
	siguienteID int
}

// NuevoRepositorio crea un repositorio vacío.
func NuevoRepositorio() *Repositorio {
	return &Repositorio{ordenes: map[int]*Orden{}, siguienteID: 1}
}

// Registrar crea la orden y le asigna el técnico, si viene uno.
// La verificación de que el cliente y el técnico existan la hace el paquete
// sistema antes de llamar aquí, para no importar los otros paquetes.
func (r *Repositorio) Registrar(d Datos) (Orden, error) {
	o, err := NuevaOrden(d)
	if err != nil {
		return Orden{}, err
	}
	if d.IDTecnico != 0 {
		if err := o.AsignarTecnico(d.IDTecnico); err != nil {
			return Orden{}, err
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	o.id = r.siguienteID
	r.siguienteID++
	r.ordenes[o.id] = o
	return *o, nil
}

// Obtener devuelve una copia de la orden.
func (r *Repositorio) Obtener(id int) (Orden, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.ordenes[id]
	if !ok {
		return Orden{}, errores.NoEncontrado("servicio", id)
	}
	return *o, nil
}

// AsignarTecnico asigna un técnico a una orden programada.
func (r *Repositorio) AsignarTecnico(id, idTecnico int) (Orden, error) {
	return r.modificar(id, func(o *Orden) error { return o.AsignarTecnico(idTecnico) })
}

// CambiarEstado cambia el estado de una orden si la transición es válida.
func (r *Repositorio) CambiarEstado(id int, estado string) (Orden, error) {
	return r.modificar(id, func(o *Orden) error { return o.CambiarEstado(estado) })
}

// modificar aplica un cambio a la orden dentro del candado. El cambio se
// prueba sobre una copia: si falla, la orden queda como estaba.
func (r *Repositorio) modificar(id int, cambio func(*Orden) error) (Orden, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	o, ok := r.ordenes[id]
	if !ok {
		return Orden{}, errores.NoEncontrado("servicio", id)
	}
	copia := *o
	if err := cambio(&copia); err != nil {
		return Orden{}, err
	}
	*o = copia
	return copia, nil
}

// Filtro selecciona órdenes al listar. Los campos vacíos no filtran.
type Filtro struct {
	Fecha     string
	IDCliente int
	Estado    string
}

// Listar devuelve las órdenes que cumplen el filtro, ordenadas por fecha e ID.
func (r *Repositorio) Listar(f Filtro) []Orden {
	r.mu.RLock()
	defer r.mu.RUnlock()
	lista := make([]Orden, 0)
	for _, o := range r.ordenes {
		if (f.Fecha == "" || o.fecha == f.Fecha) &&
			(f.IDCliente == 0 || o.idCliente == f.IDCliente) &&
			(f.Estado == "" || string(o.estado) == strings.ToLower(f.Estado)) {
			lista = append(lista, *o)
		}
	}
	sort.Slice(lista, func(i, j int) bool {
		if lista[i].fecha != lista[j].fecha {
			return lista[i].fecha < lista[j].fecha
		}
		return lista[i].id < lista[j].id
	})
	return lista
}
