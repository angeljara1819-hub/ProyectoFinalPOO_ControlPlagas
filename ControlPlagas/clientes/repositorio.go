package clientes

import (
	"sort"
	"sync"

	"controlplagas/errores"
)

// Repositorio guarda los clientes en memoria.
//
// Concurrencia: el servidor web atiende cada petición en su propia goroutine,
// así que dos peticiones pueden llegar al mismo tiempo. El candado (mutex)
// hace que solo una goroutine modifique el map a la vez. Además, el
// repositorio entrega copias de los clientes, no punteros: nadie puede
// cambiar un cliente sin pasar por el candado.
type Repositorio struct {
	mu          sync.RWMutex
	clientes    map[int]*Cliente
	siguienteID int
}

// NuevoRepositorio crea un repositorio vacío.
func NuevoRepositorio() *Repositorio {
	return &Repositorio{clientes: map[int]*Cliente{}, siguienteID: 1}
}

// Registrar valida los datos, crea el cliente y le asigna un ID.
// No acepta dos clientes con el mismo RUC.
func (r *Repositorio) Registrar(d Datos) (Cliente, error) {
	c, err := NuevoCliente(d)
	if err != nil {
		return Cliente{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, otro := range r.clientes {
		if otro.ruc == c.ruc {
			return Cliente{}, errores.Conflicto("el RUC %s ya está registrado (cliente #%d)", c.ruc, otro.id)
		}
	}
	c.id = r.siguienteID
	r.siguienteID++
	r.clientes[c.id] = c
	return *c, nil
}

// Obtener devuelve una copia del cliente con ese ID.
func (r *Repositorio) Obtener(id int) (Cliente, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.clientes[id]
	if !ok {
		return Cliente{}, errores.NoEncontrado("cliente", id)
	}
	return *c, nil
}

// Existe indica si hay un cliente con ese ID.
func (r *Repositorio) Existe(id int) bool {
	_, err := r.Obtener(id)
	return err == nil
}

// ActualizarContacto cambia el teléfono y la dirección. Un campo vacío no se
// cambia. Si un dato no es válido, no se cambia ninguno.
func (r *Repositorio) ActualizarContacto(id int, telefono, direccion string) (Cliente, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.clientes[id]
	if !ok {
		return Cliente{}, errores.NoEncontrado("cliente", id)
	}
	copia := *c // se valida sobre una copia para no dejar el cliente a medias
	if telefono != "" {
		if err := copia.SetTelefono(telefono); err != nil {
			return Cliente{}, err
		}
	}
	if direccion != "" {
		if err := copia.SetDireccion(direccion); err != nil {
			return Cliente{}, err
		}
	}
	*c = copia
	return copia, nil
}

// Eliminar da de baja al cliente.
func (r *Repositorio) Eliminar(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.clientes[id]; !ok {
		return errores.NoEncontrado("cliente", id)
	}
	delete(r.clientes, id)
	return nil
}

// Listar devuelve los clientes ordenados por ID. Con tipo vacío o "todos"
// devuelve todos; si no, solo los del tipo indicado.
func (r *Repositorio) Listar(tipo string) ([]Cliente, error) {
	var filtro Tipo
	if tipo != "" && tipo != "todos" {
		t, err := ParseTipo(tipo)
		if err != nil {
			return nil, err
		}
		filtro = t
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	lista := make([]Cliente, 0, len(r.clientes))
	for _, c := range r.clientes {
		if filtro == "" || c.tipo == filtro {
			lista = append(lista, *c)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].id < lista[j].id })
	return lista, nil
}

// Total devuelve cuántos clientes hay registrados.
func (r *Repositorio) Total() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.clientes)
}
