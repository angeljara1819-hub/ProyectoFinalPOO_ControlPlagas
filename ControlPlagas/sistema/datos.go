package sistema

import (
	"fmt"

	"controlplagas/clientes"
	"controlplagas/inspecciones"
	"controlplagas/productos"
	"controlplagas/servicios"
	"controlplagas/tecnicos"
)

// CargarDatosDeEjemplo registra clientes, técnicos, productos, servicios e
// inspecciones de ejemplo para probar el sistema desde el primer arranque.
func (s *Sistema) CargarDatosDeEjemplo() error {
	var err error

	cli := []clientes.Datos{
		{Nombre: "Panadería El Trigal", RUC: "1790012345001", Telefono: "022456789", Direccion: "Av. América N34-12, Quito", Tipo: "comercial"},
		{Nombre: "María Torres", RUC: "1712345678001", Telefono: "0998765432", Direccion: "Conocoto, calle B 15", Tipo: "residencial"},
		{Nombre: "Bodegas Andinas S.A.", RUC: "1791234567001", Telefono: "022987654", Direccion: "Parque Industrial Sur, Quito", Tipo: "industrial"},
		{Nombre: "Restaurante La Ronda", RUC: "1792233445001", Telefono: "022281133", Direccion: "Calle La Ronda Oe3-45, Quito", Tipo: "comercial"},
	}
	for _, d := range cli {
		if _, err = s.Clientes.Registrar(d); err != nil {
			return fmt.Errorf("cliente de ejemplo: %w", err)
		}
	}

	tec := []tecnicos.Datos{
		{Nombre: "Luis Paredes", Cedula: "1718293045", Especialidad: "rastreros"},
		{Nombre: "Andrea Cuenca", Cedula: "1723456789", Especialidad: "roedores"},
		{Nombre: "Jorge Salazar", Cedula: "1709876543", Especialidad: "general"},
	}
	for _, d := range tec {
		if _, err = s.Tecnicos.Registrar(d); err != nil {
			return fmt.Errorf("técnico de ejemplo: %w", err)
		}
	}

	prod := []productos.Datos{
		{Nombre: "Insecticida piretroide", RegistroSanitario: "REG-INS-0451", Unidad: "litros", StockInicial: 12, StockMinimo: 4},
		{Nombre: "Rodenticida en bloque", RegistroSanitario: "REG-ROD-0213", Unidad: "kg", StockInicial: 3.5, StockMinimo: 5}, // ya bajo el mínimo
		{Nombre: "Cebo en gel para cucarachas", RegistroSanitario: "REG-INS-0388", Unidad: "kg", StockInicial: 2, StockMinimo: 0.5},
	}
	for _, d := range prod {
		if _, err = s.Productos.Registrar(d); err != nil {
			return fmt.Errorf("producto de ejemplo: %w", err)
		}
	}

	ord := []servicios.Datos{
		{IDCliente: 1, Tipo: "rastreros", Fecha: "2026-12-14", AreaM2: 180, IDTecnico: 1},
		{IDCliente: 3, Tipo: "roedores", Fecha: "2026-12-14", AreaM2: 1200, IDTecnico: 2},
		{IDCliente: 2, Tipo: "voladores", Fecha: "2026-12-16", AreaM2: 90, IDTecnico: 3},
		{IDCliente: 4, Tipo: "rastreros", Fecha: "2026-12-16", AreaM2: 260},
	}
	for _, d := range ord {
		if _, err = s.ProgramarServicio(d); err != nil {
			return fmt.Errorf("servicio de ejemplo: %w", err)
		}
	}
	// Los dos primeros servicios ya se ejecutaron.
	for _, id := range []int{1, 2} {
		for _, e := range []servicios.Estado{servicios.EnCurso, servicios.Finalizado} {
			if _, err = s.Servicios.CambiarEstado(id, string(e)); err != nil {
				return fmt.Errorf("estado de ejemplo: %w", err)
			}
		}
	}
	if _, err = s.Productos.Consumir(1, 1.5); err != nil {
		return err
	}

	// Inspección conforme con informe a tiempo; otra no conforme con el
	// informe pendiente; y una visita de seguimiento programada.
	i1, _ := s.ProgramarInspeccion(inspecciones.Datos{IDCliente: 1, FechaVisita: "2026-12-01"})
	s.Inspecciones.RegistrarResultado(i1.ID(), inspecciones.Resultado{Conforme: true})
	s.Inspecciones.RegistrarEntregaInforme(i1.ID(), "2026-12-03")

	i2, _ := s.ProgramarInspeccion(inspecciones.Datos{IDCliente: 3, FechaVisita: "2026-12-02"})
	s.Inspecciones.RegistrarResultado(i2.ID(), inspecciones.Resultado{Conforme: false, Hallazgos: "Rastros activos de roedores en bodega posterior"})

	i3, _ := s.ProgramarInspeccion(inspecciones.Datos{IDCliente: 4, FechaVisita: "2026-11-25"})
	s.Inspecciones.RegistrarResultado(i3.ID(), inspecciones.Resultado{Conforme: true})
	s.Inspecciones.RegistrarEntregaInforme(i3.ID(), "2026-12-04") // fuera de plazo

	if _, err = s.ProgramarInspeccion(inspecciones.Datos{IDCliente: 3, FechaVisita: "2026-12-18"}); err != nil {
		return err
	}
	s.EsperarAlertas()
	return nil
}
