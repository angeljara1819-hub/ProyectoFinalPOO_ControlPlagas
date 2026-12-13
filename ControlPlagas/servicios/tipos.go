// Package servicios gestiona las órdenes de servicio: control de rastreros,
// control de insectos voladores y control de roedores. Es el núcleo del sistema.
//
// Interfaces y polimorfismo: cada tipo de control es un struct distinto que
// cumple la interfaz TipoServicio. Cada uno calcula su costo a su manera,
// pero el resto del sistema los usa igual, sin saber cuál es cuál.
package servicios

import (
	"math"
	"strings"

	"controlplagas/errores"
)

// CostoMinimo es lo mínimo que se cobra por una visita (USD).
const CostoMinimo = 25.0

// TipoServicio es la interfaz que cumplen los tres tipos de control de plagas.
type TipoServicio interface {
	Clave() string                             // identificador corto: "rastreros"
	Nombre() string                            // nombre para el usuario
	Metodo() string                            // qué se hace en la visita
	CalcularCosto(m2 float64) (float64, error) // costo del servicio según el área
}

// ---------- Control de rastreros (cucarachas, hormigas, arañas) ----------

// ControlRastreros cobra solo por metro cuadrado.
type ControlRastreros struct {
	TarifaM2 float64
}

func (ControlRastreros) Clave() string  { return "rastreros" }
func (ControlRastreros) Nombre() string { return "Control de rastreros" }
func (ControlRastreros) Metodo() string {
	return "aspersión de insecticida y gel en grietas y zonas de cocina"
}

// CalcularCosto: área × tarifa, con el mínimo por visita.
func (c ControlRastreros) CalcularCosto(m2 float64) (float64, error) {
	if err := validarArea(m2); err != nil {
		return 0, err
	}
	return conMinimo(m2 * c.TarifaM2), nil
}

// ---------- Control de insectos voladores (moscas, mosquitos) ----------

// ControlVoladores cobra por metro cuadrado más el equipo de trampas de luz UV.
type ControlVoladores struct {
	TarifaM2      float64
	CargoTrampaUV float64 // por cada trampa instalada
	M2PorTrampa   float64 // área que cubre cada trampa
}

func (ControlVoladores) Clave() string  { return "voladores" }
func (ControlVoladores) Nombre() string { return "Control de insectos voladores" }
func (ControlVoladores) Metodo() string {
	return "nebulización y trampas de luz UV"
}

// CalcularCosto: área × tarifa + una trampa UV por cada M2PorTrampa.
func (c ControlVoladores) CalcularCosto(m2 float64) (float64, error) {
	if err := validarArea(m2); err != nil {
		return 0, err
	}
	trampas := math.Ceil(m2 / c.M2PorTrampa)
	return conMinimo(m2*c.TarifaM2 + trampas*c.CargoTrampaUV), nil
}

// ---------- Control de roedores ----------

// ControlRoedores cobra por metro cuadrado más las estaciones cebaderas.
type ControlRoedores struct {
	TarifaM2       float64
	CostoEstacion  float64 // por cada estación cebadera
	M2PorEstacion  float64 // área que cubre cada estación
	EstacionMinima int     // estaciones mínimas en cualquier local
}

func (ControlRoedores) Clave() string  { return "roedores" }
func (ControlRoedores) Nombre() string { return "Control de roedores" }
func (ControlRoedores) Metodo() string {
	return "estaciones cebaderas con rodenticida en bloque y monitoreo"
}

// CalcularCosto: área × tarifa + estaciones cebaderas (nunca menos del mínimo).
func (c ControlRoedores) CalcularCosto(m2 float64) (float64, error) {
	if err := validarArea(m2); err != nil {
		return 0, err
	}
	estaciones := math.Max(math.Ceil(m2/c.M2PorEstacion), float64(c.EstacionMinima))
	return conMinimo(m2*c.TarifaM2 + estaciones*c.CostoEstacion), nil
}

// ---------- Catálogo de tipos ----------

// catalogo guarda un valor de cada tipo, en el orden en que se muestran.
// El slice es de la interfaz: puede guardar structs distintos.
var catalogo = []TipoServicio{
	ControlRastreros{TarifaM2: 0.80},
	ControlVoladores{TarifaM2: 0.60, CargoTrampaUV: 12, M2PorTrampa: 150},
	ControlRoedores{TarifaM2: 0.40, CostoEstacion: 3.50, M2PorEstacion: 100, EstacionMinima: 4},
}

// Tipos devuelve todos los tipos de servicio.
func Tipos() []TipoServicio {
	return append([]TipoServicio(nil), catalogo...)
}

// BuscarTipo convierte lo que escribe el usuario en el tipo de servicio.
// Acepta "rastreros", "Control de rastreros", "insectos voladores", "ROEDORES"…
func BuscarTipo(texto string) (TipoServicio, error) {
	sinTildes := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u")
	t := sinTildes.Replace(strings.ToLower(strings.TrimSpace(texto)))
	raices := map[string]string{"rastreros": "rastrero", "voladores": "volador", "roedores": "roedor"}
	for _, tipo := range catalogo {
		if strings.Contains(t, raices[tipo.Clave()]) {
			return tipo, nil
		}
	}
	return nil, errores.Validacion("tipo", "use rastreros, voladores o roedores")
}

// Cotizar calcula el costo de un tipo de servicio para un área, sin crear la orden.
func Cotizar(tipo string, m2 float64) (TipoServicio, float64, error) {
	t, err := BuscarTipo(tipo)
	if err != nil {
		return nil, 0, err
	}
	costo, err := t.CalcularCosto(m2)
	return t, costo, err
}

func validarArea(m2 float64) error {
	if m2 <= 0 || math.IsNaN(m2) || math.IsInf(m2, 0) {
		return errores.Validacion("área", "debe ser mayor que cero")
	}
	if m2 > 100000 {
		return errores.Validacion("área", "no puede superar 100000 m²")
	}
	return nil
}

// conMinimo aplica el costo mínimo por visita y redondea a centavos.
func conMinimo(costo float64) float64 {
	if costo < CostoMinimo {
		costo = CostoMinimo
	}
	return math.Round(costo*100) / 100
}
