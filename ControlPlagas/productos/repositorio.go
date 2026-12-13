package productos

import (
	"sort"
	"sync"
	"time"

	"controlplagas/errores"
)

// Alerta avisa que un producto llegó a su stock mínimo o por debajo.
type Alerta struct {
	IDProducto int       `json:"id_producto"`
	Producto   string    `json:"producto"`
	Stock      float64   `json:"stock"`
	Minimo     float64   `json:"stock_minimo"`
	Unidad     string    `json:"unidad"`
	Nivel      string    `json:"nivel"`
	Momento    time.Time `json:"momento"`
}

// Repositorio guarda los productos en memoria, protegido con un mutex, y
// publica las alertas de desabastecimiento en un canal.
type Repositorio struct {
	mu          sync.RWMutex
	productos   map[int]*Producto
	siguienteID int
	alertas     chan Alerta
}

// NuevoRepositorio crea un repositorio vacío. buffer es la capacidad del
// canal de alertas: si nadie lo escucha y se llena, las alertas nuevas se
// descartan en vez de bloquear el programa.
func NuevoRepositorio(buffer int) *Repositorio {
	return &Repositorio{productos: map[int]*Producto{}, siguienteID: 1, alertas: make(chan Alerta, buffer)}
}

// Alertas devuelve el canal de solo lectura por donde llegan las alertas.
func (r *Repositorio) Alertas() <-chan Alerta {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.alertas
}

// Cerrar cierra el canal de alertas: la goroutine que lo escucha termina.
func (r *Repositorio) Cerrar() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.alertas != nil {
		close(r.alertas)
		r.alertas = nil
	}
}

// Registrar agrega un producto. No acepta registros sanitarios repetidos.
func (r *Repositorio) Registrar(d Datos) (Producto, error) {
	p, err := NuevoProducto(d)
	if err != nil {
		return Producto{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, otro := range r.productos {
		if otro.registro == p.registro {
			return Producto{}, errores.Conflicto("el registro %s ya pertenece al producto #%d: registre un ingreso de stock", p.registro, otro.id)
		}
	}
	p.id = r.siguienteID
	r.siguienteID++
	r.productos[p.id] = p
	r.alertarSiHaceFalta(p)
	return *p, nil
}

// Obtener devuelve una copia del producto.
func (r *Repositorio) Obtener(id int) (Producto, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.productos[id]
	if !ok {
		return Producto{}, errores.NoEncontrado("producto", id)
	}
	return *p, nil
}

// Ingresar suma stock (compra o reposición) y devuelve el producto actualizado.
func (r *Repositorio) Ingresar(id int, cantidad float64) (Producto, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.productos[id]
	if !ok {
		return Producto{}, errores.NoEncontrado("producto", id)
	}
	if err := p.Ingresar(cantidad); err != nil {
		return Producto{}, err
	}
	return *p, nil
}

// Consumir descuenta stock y, si el producto queda en su mínimo o por
// debajo, envía una alerta por el canal.
func (r *Repositorio) Consumir(id int, cantidad float64) (Producto, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.productos[id]
	if !ok {
		return Producto{}, errores.NoEncontrado("producto", id)
	}
	if err := p.Consumir(cantidad); err != nil {
		return Producto{}, err
	}
	r.alertarSiHaceFalta(p)
	return *p, nil
}

// alertarSiHaceFalta envía la alerta sin bloquear (select con default):
// registrar un consumo nunca se queda esperando a que alguien lea el canal.
// Se llama con el candado tomado.
func (r *Repositorio) alertarSiHaceFalta(p *Producto) {
	if r.alertas == nil || !p.NecesitaReposicion() {
		return
	}
	alerta := Alerta{
		IDProducto: p.id, Producto: p.nombre, Stock: p.stock, Minimo: p.minimo,
		Unidad: p.unidad, Nivel: p.Nivel(), Momento: time.Now(),
	}
	select {
	case r.alertas <- alerta:
	default: // canal lleno: se descarta la alerta
	}
}

// Listar devuelve los productos ordenados por ID; con soloBajoMinimo=true
// devuelve solo los que hay que reponer.
func (r *Repositorio) Listar(soloBajoMinimo bool) []Producto {
	r.mu.RLock()
	defer r.mu.RUnlock()
	lista := make([]Producto, 0, len(r.productos))
	for _, p := range r.productos {
		if !soloBajoMinimo || p.NecesitaReposicion() {
			lista = append(lista, *p)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].id < lista[j].id })
	return lista
}
