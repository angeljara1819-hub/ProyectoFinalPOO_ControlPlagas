// Package sistema une los cinco módulos de PlagaControl.
//
// Los paquetes clientes, tecnicos, servicios, productos e inspecciones no se
// importan entre sí (Go no permite dependencias circulares). Sistema es el
// único que los conoce a todos: verifica en un módulo antes de llamar a otro.
// Tanto el menú de consola como el servidor web usan el mismo Sistema, así
// que comparten los mismos datos.
package sistema

import (
	"sync"
	"time"

	"controlplagas/clientes"
	"controlplagas/errores"
	"controlplagas/inspecciones"
	"controlplagas/productos"
	"controlplagas/servicios"
	"controlplagas/tecnicos"
)

// maxAlertasGuardadas limita el historial de alertas en memoria.
const maxAlertasGuardadas = 50

// Sistema reúne los repositorios de todos los módulos.
type Sistema struct {
	Clientes     *clientes.Repositorio
	Tecnicos     *tecnicos.Repositorio
	Servicios    *servicios.Repositorio
	Productos    *productos.Repositorio
	Inspecciones *inspecciones.Repositorio

	muAlertas sync.Mutex
	alertas   []productos.Alerta
	avisar    func(productos.Alerta) // opcional: el menú imprime la alerta
	monitor   sync.WaitGroup
}

// Nuevo crea el sistema vacío y arranca la goroutine que escucha las alertas
// de stock. avisar puede ser nil; si no, se llama con cada alerta nueva.
func Nuevo(avisar func(productos.Alerta)) *Sistema {
	s := &Sistema{
		Clientes:     clientes.NuevoRepositorio(),
		Tecnicos:     tecnicos.NuevoRepositorio(),
		Servicios:    servicios.NuevoRepositorio(),
		Productos:    productos.NuevoRepositorio(20),
		Inspecciones: inspecciones.NuevoRepositorio(),
		avisar:       avisar,
	}
	s.monitor.Add(1)
	go s.monitorDeAlertas(s.Productos.Alertas())
	return s
}

// monitorDeAlertas corre en su propia goroutine: recibe cada alerta por el
// canal y la guarda en el historial. Termina cuando se cierra el canal.
func (s *Sistema) monitorDeAlertas(alertas <-chan productos.Alerta) {
	defer s.monitor.Done()
	for alerta := range alertas {
		s.muAlertas.Lock()
		s.alertas = append(s.alertas, alerta)
		if len(s.alertas) > maxAlertasGuardadas {
			s.alertas = s.alertas[len(s.alertas)-maxAlertasGuardadas:]
		}
		s.muAlertas.Unlock()
		if s.avisar != nil {
			s.avisar(alerta)
		}
	}
}

// HistorialAlertas devuelve las alertas recibidas, de la más reciente a la más antigua.
func (s *Sistema) HistorialAlertas() []productos.Alerta {
	s.muAlertas.Lock()
	defer s.muAlertas.Unlock()
	lista := make([]productos.Alerta, len(s.alertas))
	for i, a := range s.alertas {
		lista[len(s.alertas)-1-i] = a
	}
	return lista
}

// EsperarAlertas espera un momento a que el monitor procese las alertas
// pendientes en el canal (lo usan las pruebas y los datos de ejemplo).
func (s *Sistema) EsperarAlertas() {
	for i := 0; i < 50 && len(s.Productos.Alertas()) > 0; i++ {
		time.Sleep(2 * time.Millisecond)
	}
	time.Sleep(5 * time.Millisecond)
}

// Cerrar detiene la goroutine de alertas.
func (s *Sistema) Cerrar() {
	s.Productos.Cerrar()
	s.monitor.Wait()
}

// ---------- Operaciones que coordinan varios módulos ----------

// ProgramarServicio verifica que el cliente exista y que el técnico esté
// activo y tenga la especialidad, y solo entonces crea la orden.
func (s *Sistema) ProgramarServicio(d servicios.Datos) (servicios.Orden, error) {
	if !s.Clientes.Existe(d.IDCliente) {
		return servicios.Orden{}, errores.NoEncontrado("cliente", d.IDCliente)
	}
	if d.IDTecnico != 0 {
		tipo, err := servicios.BuscarTipo(d.Tipo)
		if err != nil {
			return servicios.Orden{}, err
		}
		if err := s.verificarTecnico(d.IDTecnico, tipo.Clave()); err != nil {
			return servicios.Orden{}, err
		}
	}
	return s.Servicios.Registrar(d)
}

// AsignarTecnico asigna un técnico a una orden ya programada.
func (s *Sistema) AsignarTecnico(idServicio, idTecnico int) (servicios.Orden, error) {
	orden, err := s.Servicios.Obtener(idServicio)
	if err != nil {
		return servicios.Orden{}, err
	}
	if err := s.verificarTecnico(idTecnico, orden.Tipo().Clave()); err != nil {
		return servicios.Orden{}, err
	}
	return s.Servicios.AsignarTecnico(idServicio, idTecnico)
}

func (s *Sistema) verificarTecnico(idTecnico int, tipoServicio string) error {
	t, err := s.Tecnicos.Obtener(idTecnico)
	if err != nil {
		return err
	}
	if !t.Activo() {
		return errores.Conflicto("el técnico #%d no está activo", idTecnico)
	}
	if !t.PuedeAtender(tipoServicio) {
		return errores.Conflicto("el técnico #%d es especialista en %s, no en %s", idTecnico, t.Especialidad(), tipoServicio)
	}
	return nil
}

// ProgramarInspeccion verifica que el cliente exista y agenda la visita.
func (s *Sistema) ProgramarInspeccion(d inspecciones.Datos) (inspecciones.Inspeccion, error) {
	if !s.Clientes.Existe(d.IDCliente) {
		return inspecciones.Inspeccion{}, errores.NoEncontrado("cliente", d.IDCliente)
	}
	return s.Inspecciones.Programar(d)
}

// EliminarCliente no deja borrar un cliente que tiene servicios pendientes.
func (s *Sistema) EliminarCliente(id int) error {
	if !s.Clientes.Existe(id) {
		return errores.NoEncontrado("cliente", id)
	}
	for _, estado := range []servicios.Estado{servicios.Programado, servicios.EnCurso} {
		if n := len(s.Servicios.Listar(servicios.Filtro{IDCliente: id, Estado: string(estado)})); n > 0 {
			return errores.Conflicto("el cliente #%d tiene %d servicio(s) %s: cancélelos o finalícelos primero", id, n, estado)
		}
	}
	return s.Clientes.Eliminar(id)
}

// CambiarEstadoTecnico no deja desactivar un técnico con servicios en curso.
func (s *Sistema) CambiarEstadoTecnico(id int, activo bool) (tecnicos.Tecnico, error) {
	if !activo {
		for _, o := range s.Servicios.Listar(servicios.Filtro{Estado: string(servicios.EnCurso)}) {
			if o.IDTecnico() == id {
				return tecnicos.Tecnico{}, errores.Conflicto("el técnico #%d tiene el servicio #%d en curso", id, o.ID())
			}
		}
	}
	return s.Tecnicos.CambiarEstado(id, activo)
}
