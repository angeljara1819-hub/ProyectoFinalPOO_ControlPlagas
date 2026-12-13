// Package productos gestiona el inventario de productos químicos
// (insecticidas, rodenticidas, cebos) que se usan en los servicios.
//
// Cada producto tiene un stock mínimo. Cuando un consumo deja el stock en ese
// nivel o por debajo, el repositorio envía una Alerta por un canal (chan).
// Una goroutine del paquete sistema escucha ese canal y guarda el historial
// de alertas, sin frenar a quien registró el consumo.
package productos

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"controlplagas/errores"
	"controlplagas/validar"
)

// Niveles de stock.
const (
	NivelNormal  = "normal"
	NivelReponer = "reponer"
	NivelAgotado = "agotado"
)

// Producto es un producto químico del inventario. Sus campos son privados.
type Producto struct {
	id       int
	nombre   string
	registro string // registro sanitario (ARCSA / Agrocalidad)
	unidad   string
	stock    float64
	minimo   float64
}

// Datos son los datos para registrar un producto (JSON de POST /api/productos).
type Datos struct {
	Nombre            string  `json:"nombre"`
	RegistroSanitario string  `json:"registro_sanitario"`
	Unidad            string  `json:"unidad"`
	StockInicial      float64 `json:"stock_inicial"`
	StockMinimo       float64 `json:"stock_minimo"`
}

// NuevoProducto es el constructor: valida los datos del producto.
func NuevoProducto(d Datos) (*Producto, error) {
	nombre, err := validar.Obligatorio("nombre", d.Nombre)
	if err != nil {
		return nil, err
	}
	registro, err := validar.Obligatorio("registro_sanitario", d.RegistroSanitario)
	if err != nil {
		return nil, errores.Validacion("registro_sanitario", "el producto debe tener registro sanitario")
	}
	unidad, err := validar.Obligatorio("unidad", d.Unidad)
	if err != nil {
		return nil, errores.Validacion("unidad", "indique litros, kg o unidades")
	}
	if !cantidadValida(d.StockInicial, true) || !cantidadValida(d.StockMinimo, true) {
		return nil, errores.Validacion("stock", "el stock inicial y el mínimo no pueden ser negativos")
	}
	return &Producto{
		nombre: nombre, registro: strings.ToUpper(registro), unidad: strings.ToLower(unidad),
		stock: d.StockInicial, minimo: d.StockMinimo,
	}, nil
}

// Getters.
func (p Producto) ID() int                  { return p.id }
func (p Producto) Nombre() string           { return p.nombre }
func (p Producto) Registro() string         { return p.registro }
func (p Producto) Unidad() string           { return p.unidad }
func (p Producto) Stock() float64           { return p.stock }
func (p Producto) Minimo() float64          { return p.minimo }
func (p Producto) NecesitaReposicion() bool { return p.stock <= p.minimo }

// Nivel clasifica el stock: agotado, reponer (en el mínimo o por debajo) o normal.
func (p Producto) Nivel() string {
	switch {
	case p.stock == 0:
		return NivelAgotado
	case p.stock <= p.minimo:
		return NivelReponer
	default:
		return NivelNormal
	}
}

// Ingresar suma una compra o reposición al stock.
func (p *Producto) Ingresar(cantidad float64) error {
	if !cantidadValida(cantidad, false) {
		return errores.Validacion("cantidad", "debe ser mayor que cero")
	}
	p.stock = redondear(p.stock + cantidad)
	return nil
}

// Consumir descuenta lo que se usó en un servicio. No deja el stock negativo.
func (p *Producto) Consumir(cantidad float64) error {
	if !cantidadValida(cantidad, false) {
		return errores.Validacion("cantidad", "debe ser mayor que cero")
	}
	if cantidad > p.stock {
		return errores.Conflicto("stock insuficiente de %s: hay %.2f %s y se piden %.2f",
			p.nombre, p.stock, p.unidad, cantidad)
	}
	p.stock = redondear(p.stock - cantidad)
	return nil
}

func (p Producto) String() string {
	return fmt.Sprintf("#%d %s | reg. %s | stock %.2f %s | mínimo %.2f | %s",
		p.id, p.nombre, p.registro, p.stock, p.unidad, p.minimo, strings.ToUpper(p.Nivel()))
}

// MarshalJSON publica el producto con su nivel de stock.
func (p Producto) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ID       int     `json:"id"`
		Nombre   string  `json:"nombre"`
		Registro string  `json:"registro_sanitario"`
		Unidad   string  `json:"unidad"`
		Stock    float64 `json:"stock"`
		Minimo   float64 `json:"stock_minimo"`
		Nivel    string  `json:"nivel"`
	}{p.id, p.nombre, p.registro, p.unidad, p.stock, p.minimo, p.Nivel()})
}

// cantidadValida rechaza negativos, NaN e infinitos; con ceroPermitido=false
// también rechaza el cero.
func cantidadValida(c float64, ceroPermitido bool) bool {
	if math.IsNaN(c) || math.IsInf(c, 0) || c < 0 || c > 1e6 {
		return false
	}
	return ceroPermitido || c > 0
}

// redondear evita errores de punto flotante como 3.4999999.
func redondear(x float64) float64 { return math.Round(x*1000) / 1000 }
