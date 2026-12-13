package sistema

import (
	"math"
	"sync"
	"time"

	"controlplagas/inspecciones"
	"controlplagas/servicios"
)

// Indicadores es el tablero de gestión del negocio (GET /api/indicadores).
type Indicadores struct {
	Clientes             int            `json:"clientes"`
	TecnicosActivos      int            `json:"tecnicos_activos"`
	ServiciosPorEstado   map[string]int `json:"servicios_por_estado"`
	IngresosFinalizados  float64        `json:"ingresos_finalizados_usd"`
	IngresosProgramados  float64        `json:"ingresos_programados_usd"`
	ProductosPorReponer  int            `json:"productos_por_reponer"`
	CumplimientoCalidad  float64        `json:"cumplimiento_calidad_pct"`
	CumplimientoInformes float64        `json:"cumplimiento_informes_pct"`
	InformesPendientes   int            `json:"informes_pendientes"`
	NoConformidades      int            `json:"no_conformidades"`
	GeneradoEn           time.Time      `json:"generado_en"`
}

// parcial es una parte del cálculo: cada goroutine devuelve una función que
// llena su parte de los indicadores.
type parcial func(*Indicadores)

// CalcularIndicadores calcula cada grupo de indicadores en una goroutine
// distinta. Las goroutines envían su resultado por un canal y esta función
// los junta. Si un módulo tuviera muchos datos, los demás no lo esperan.
func (s *Sistema) CalcularIndicadores() Indicadores {
	calculos := []func() parcial{
		s.calcularClientesYTecnicos,
		s.calcularServicios,
		s.calcularInventario,
		s.calcularInspecciones,
	}

	resultados := make(chan parcial, len(calculos))
	var wg sync.WaitGroup
	for _, calcular := range calculos {
		wg.Add(1)
		go func(calcular func() parcial) { // una goroutine por grupo
			defer wg.Done()
			resultados <- calcular()
		}(calcular)
	}
	// Cuando terminan todas las goroutines se cierra el canal, y el for de
	// abajo sale del range.
	go func() {
		wg.Wait()
		close(resultados)
	}()

	ind := Indicadores{ServiciosPorEstado: map[string]int{}, GeneradoEn: time.Now()}
	for p := range resultados {
		p(&ind) // solo esta goroutine escribe en ind: no hay carrera de datos
	}
	return ind
}

func (s *Sistema) calcularClientesYTecnicos() parcial {
	clientes := s.Clientes.Total()
	activos := len(s.Tecnicos.Listar(true))
	return func(i *Indicadores) {
		i.Clientes = clientes
		i.TecnicosActivos = activos
	}
}

func (s *Sistema) calcularServicios() parcial {
	porEstado := map[string]int{}
	for _, e := range servicios.Estados() {
		porEstado[string(e)] = 0
	}
	var finalizados, programados float64
	for _, o := range s.Servicios.Listar(servicios.Filtro{}) {
		porEstado[string(o.Estado())]++
		switch o.Estado() {
		case servicios.Finalizado:
			finalizados += o.Costo()
		case servicios.Programado, servicios.EnCurso:
			programados += o.Costo()
		}
	}
	return func(i *Indicadores) {
		i.ServiciosPorEstado = porEstado
		i.IngresosFinalizados = math.Round(finalizados*100) / 100
		i.IngresosProgramados = math.Round(programados*100) / 100
	}
}

func (s *Sistema) calcularInventario() parcial {
	n := len(s.Productos.Listar(true))
	return func(i *Indicadores) { i.ProductosPorReponer = n }
}

func (s *Sistema) calcularInspecciones() parcial {
	calidad, informes := s.Inspecciones.Cumplimiento(0)
	pendientes := len(s.Inspecciones.Listar(inspecciones.Filtro{Pendientes: true}))
	noConformes := len(s.Inspecciones.Listar(inspecciones.Filtro{NoConformes: true}))
	return func(i *Indicadores) {
		i.CumplimientoCalidad = calidad
		i.CumplimientoInformes = informes
		i.InformesPendientes = pendientes
		i.NoConformidades = noConformes
	}
}
