package main

// menu.go es la interfaz de consola. Cada opción pide los datos, llama al
// sistema y muestra el resultado o el error. No contiene reglas del negocio:
// esas viven en los paquetes.

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"controlplagas/clientes"
	"controlplagas/inspecciones"
	"controlplagas/productos"
	"controlplagas/servicios"
	"controlplagas/sistema"
	"controlplagas/tecnicos"
)

var (
	entrada        = bufio.NewScanner(os.Stdin)
	entradaCerrada bool
)

// opcion es una entrada del menú: su texto y la función que ejecuta.
type opcion struct {
	texto  string
	accion func(*sistema.Sistema)
}

// grupos organiza el menú. Las funciones se guardan como valores.
var grupos = []struct {
	titulo   string
	opciones []opcion
}{
	{"CLIENTES Y TÉCNICOS", []opcion{
		{"Registrar cliente", opcionRegistrarCliente},
		{"Listar clientes", opcionListarClientes},
		{"Actualizar contacto de un cliente", opcionActualizarCliente},
		{"Registrar técnico", opcionRegistrarTecnico},
		{"Listar técnicos", opcionListarTecnicos},
	}},
	{"SERVICIOS", []opcion{
		{"Programar servicio", opcionProgramarServicio},
		{"Agenda de servicios por fecha", opcionAgendaServicios},
		{"Cambiar estado de un servicio", opcionCambiarEstadoServicio},
		{"Cotizar un servicio", opcionCotizar},
	}},
	{"INVENTARIO DE PRODUCTOS", []opcion{
		{"Registrar producto nuevo", opcionRegistrarProducto},
		{"Ingresar stock (compra)", opcionIngresarStock},
		{"Registrar consumo", opcionRegistrarConsumo},
		{"Ver inventario y alertas", opcionVerInventario},
	}},
	{"INSPECCIONES E INFORMES TÉCNICOS", []opcion{
		{"Programar inspección", opcionProgramarInspeccion},
		{"Agenda de inspecciones por fecha", opcionAgendaInspecciones},
		{"Inspecciones de un cliente", opcionInspeccionesDeCliente},
		{"Registrar resultado de inspección", opcionRegistrarResultado},
		{"Registrar entrega de informe técnico", opcionRegistrarInforme},
	}},
	{"INDICADORES", []opcion{
		{"Indicadores del negocio (cálculo concurrente)", opcionIndicadores},
	}},
}

// ejecutarMenu muestra el menú hasta que el usuario elige 0 o se cierra la entrada.
func ejecutarMenu(sis *sistema.Sistema) {
	acciones := map[string]func(*sistema.Sistema){}
	n := 1
	for _, g := range grupos {
		for _, o := range g.opciones {
			acciones[strconv.Itoa(n)] = o.accion
			n++
		}
	}
	for {
		mostrarMenu()
		eleccion := leer("Opción: ")
		if entradaCerrada || eleccion == "0" {
			return
		}
		if accion, ok := acciones[eleccion]; ok {
			accion(sis)
		} else {
			fmt.Println("Opción no válida.")
		}
	}
}

func mostrarMenu() {
	n := 1
	for _, g := range grupos {
		fmt.Printf("\n--- %s ---\n", g.titulo)
		for _, o := range g.opciones {
			fmt.Printf("%2d. %s\n", n, o.texto)
			n++
		}
	}
	fmt.Println(" 0. Salir")
}

// ---------- Clientes y técnicos ----------

func opcionRegistrarCliente(sis *sistema.Sistema) {
	c, err := sis.Clientes.Registrar(clientes.Datos{
		Nombre:    leer("Nombre o razón social: "),
		RUC:       leer("RUC (13 dígitos): "),
		Telefono:  leer("Teléfono (9 o 10 dígitos): "),
		Direccion: leer("Dirección: "),
		Tipo:      leer("Tipo (residencial, comercial, industrial): "),
	})
	mostrar("Cliente registrado", c, err)
}

func opcionListarClientes(sis *sistema.Sistema) {
	lista, err := sis.Clientes.Listar(leer("Tipo (residencial, comercial, industrial o Enter = todos): "))
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	imprimir("Clientes", lista)
}

func opcionActualizarCliente(sis *sistema.Sistema) {
	id := leerEntero("ID del cliente: ")
	c, err := sis.Clientes.ActualizarContacto(id,
		leer("Teléfono nuevo (Enter = no cambiar): "),
		leer("Dirección nueva (Enter = no cambiar): "))
	mostrar("Cliente actualizado", c, err)
}

func opcionRegistrarTecnico(sis *sistema.Sistema) {
	t, err := sis.Tecnicos.Registrar(tecnicos.Datos{
		Nombre:       leer("Nombre completo: "),
		Cedula:       leer("Cédula (10 dígitos): "),
		Especialidad: leer("Especialidad (rastreros, voladores, roedores, general): "),
	})
	mostrar("Técnico registrado", t, err)
}

func opcionListarTecnicos(sis *sistema.Sistema) {
	imprimir("Técnicos", sis.Tecnicos.Listar(false))
}

// ---------- Servicios ----------

func opcionProgramarServicio(sis *sistema.Sistema) {
	lista, _ := sis.Clientes.Listar("")
	imprimir("Clientes", lista)
	idCliente := leerEntero("ID del cliente: ")
	mostrarTipos()
	tipo := leer("Tipo de servicio: ")
	fecha := leer("Fecha (AAAA-MM-DD): ")
	area := leerNumero("Área en m²: ")
	imprimir("Técnicos activos", sis.Tecnicos.Listar(true))
	idTecnico := leerEntero("ID del técnico (0 = asignar después): ")

	o, err := sis.ProgramarServicio(servicios.Datos{
		IDCliente: idCliente, Tipo: tipo, Fecha: fecha, AreaM2: area, IDTecnico: idTecnico,
	})
	mostrar("Servicio programado", o, err)
}

func opcionAgendaServicios(sis *sistema.Sistema) {
	fecha := leer("Fecha (AAAA-MM-DD, Enter = todas): ")
	imprimir("Servicios", sis.Servicios.Listar(servicios.Filtro{Fecha: fecha}))
}

func opcionCambiarEstadoServicio(sis *sistema.Sistema) {
	id := leerEntero("ID del servicio: ")
	o, err := sis.Servicios.CambiarEstado(id, leer("Nuevo estado (en curso, finalizado, cancelado): "))
	mostrar("Servicio actualizado", o, err)
}

func opcionCotizar(sis *sistema.Sistema) {
	mostrarTipos()
	tipo, costo, err := servicios.Cotizar(leer("Tipo de servicio: "), leerNumero("Área en m²: "))
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("%s: USD %.2f (%s)\n", tipo.Nombre(), costo, tipo.Metodo())
}

// mostrarTipos recorre los tipos a través de la interfaz TipoServicio.
func mostrarTipos() {
	fmt.Println("--- Tipos de servicio ---")
	for _, t := range servicios.Tipos() {
		fmt.Printf("%-10s %s: %s\n", t.Clave(), t.Nombre(), t.Metodo())
	}
}

// ---------- Inventario ----------

func opcionRegistrarProducto(sis *sistema.Sistema) {
	p, err := sis.Productos.Registrar(productos.Datos{
		Nombre:            leer("Nombre del producto: "),
		RegistroSanitario: leer("Registro sanitario: "),
		Unidad:            leer("Unidad (litros, kg, unidades): "),
		StockInicial:      leerNumero("Stock inicial: "),
		StockMinimo:       leerNumero("Stock mínimo (nivel de alerta): "),
	})
	mostrar("Producto registrado", p, err)
}

func opcionIngresarStock(sis *sistema.Sistema) {
	imprimir("Inventario", sis.Productos.Listar(false))
	p, err := sis.Productos.Ingresar(leerEntero("ID del producto: "), leerNumero("Cantidad que ingresa: "))
	mostrar("Ingreso registrado", p, err)
}

func opcionRegistrarConsumo(sis *sistema.Sistema) {
	imprimir("Inventario", sis.Productos.Listar(false))
	p, err := sis.Productos.Consumir(leerEntero("ID del producto: "), leerNumero("Cantidad usada: "))
	mostrar("Consumo registrado", p, err)
	sis.EsperarAlertas() // la goroutine monitor imprime la alerta, si la hay
}

func opcionVerInventario(sis *sistema.Sistema) {
	imprimir("Inventario", sis.Productos.Listar(false))
	imprimir("Productos por reponer", sis.Productos.Listar(true))
}

// ---------- Inspecciones ----------

func opcionProgramarInspeccion(sis *sistema.Sistema) {
	i, err := sis.ProgramarInspeccion(inspecciones.Datos{
		IDCliente:   leerEntero("ID del cliente: "),
		FechaVisita: leer("Fecha de la visita (AAAA-MM-DD): "),
	})
	mostrar("Inspección programada", i, err)
}

func opcionAgendaInspecciones(sis *sistema.Sistema) {
	imprimir("Agenda de inspecciones", sis.Inspecciones.Listar(inspecciones.Filtro{Fecha: leer("Fecha (AAAA-MM-DD): ")}))
}

func opcionInspeccionesDeCliente(sis *sistema.Sistema) {
	id := leerEntero("ID del cliente: ")
	c, err := sis.Clientes.Obtener(id)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Cliente:", c)
	imprimir("Inspecciones", sis.Inspecciones.Listar(inspecciones.Filtro{IDCliente: id}))
	calidad, informes := sis.Inspecciones.Cumplimiento(id)
	fmt.Printf("Conformes: %.1f %% · Informes a tiempo: %.1f %%\n", calidad, informes)
}

func opcionRegistrarResultado(sis *sistema.Sistema) {
	id := leerEntero("ID de la inspección: ")
	conforme := strings.EqualFold(leer("¿Conforme? (s/n): "), "s")
	hallazgos := leer("Hallazgos (obligatorio si no es conforme): ")
	i, err := sis.Inspecciones.RegistrarResultado(id, inspecciones.Resultado{Conforme: conforme, Hallazgos: hallazgos})
	mostrar("Resultado registrado", i, err)
}

func opcionRegistrarInforme(sis *sistema.Sistema) {
	imprimir("Informes pendientes", sis.Inspecciones.Listar(inspecciones.Filtro{Pendientes: true}))
	id := leerEntero("ID de la inspección: ")
	i, err := sis.Inspecciones.RegistrarEntregaInforme(id, leer("Fecha de entrega (AAAA-MM-DD): "))
	mostrar("Entrega registrada", i, err)
}

// ---------- Indicadores ----------

func opcionIndicadores(sis *sistema.Sistema) {
	ind := sis.CalcularIndicadores()
	fmt.Println("--- Indicadores ---")
	fmt.Printf("Clientes: %d · Técnicos activos: %d\n", ind.Clientes, ind.TecnicosActivos)
	for _, e := range servicios.Estados() {
		fmt.Printf("Servicios %s: %d\n", e, ind.ServiciosPorEstado[string(e)])
	}
	fmt.Printf("Ingresos de servicios finalizados: USD %.2f · por cobrar: USD %.2f\n", ind.IngresosFinalizados, ind.IngresosProgramados)
	fmt.Printf("Productos por reponer: %d\n", ind.ProductosPorReponer)
	fmt.Printf("Inspecciones conformes: %.1f %% · Informes a tiempo: %.1f %%\n", ind.CumplimientoCalidad, ind.CumplimientoInformes)
	imprimir("No conformidades", sis.Inspecciones.Listar(inspecciones.Filtro{NoConformes: true}))
	imprimir("Informes pendientes", sis.Inspecciones.Listar(inspecciones.Filtro{Pendientes: true}))
	imprimir("Historial de alertas de stock", alertasComoTexto(sis.HistorialAlertas()))
}

// ---------- Lectura e impresión ----------

// leer muestra un mensaje y devuelve la línea escrita. Si la entrada se
// cierra (fin de archivo), marca entradaCerrada y devuelve "".
func leer(mensaje string) string {
	if entradaCerrada {
		return ""
	}
	fmt.Print(mensaje)
	if !entrada.Scan() {
		entradaCerrada = true
		return ""
	}
	return strings.TrimSpace(entrada.Text())
}

// leerNumero acepta coma o punto decimal; si no es un número devuelve -1 y
// la validación del paquete rechaza el dato con su propio mensaje.
func leerNumero(mensaje string) float64 {
	n, err := strconv.ParseFloat(strings.ReplaceAll(leer(mensaje), ",", "."), 64)
	if err != nil {
		return -1
	}
	return n
}

func leerEntero(mensaje string) int {
	n, err := strconv.Atoi(leer(mensaje))
	if err != nil {
		return 0
	}
	return n
}

// mostrar imprime el resultado de una operación o su error.
func mostrar(titulo string, valor fmt.Stringer, err error) {
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("%s: %s\n", titulo, valor)
}

// imprimir es una función genérica: acepta una lista de cualquier tipo que
// cumpla la interfaz fmt.Stringer (clientes, técnicos, órdenes, productos,
// inspecciones…). Es polimorfismo mediante interfaces.
func imprimir[T fmt.Stringer](titulo string, lista []T) {
	fmt.Printf("--- %s (%d) ---\n", titulo, len(lista))
	if len(lista) == 0 {
		fmt.Println("(sin resultados)")
	}
	for _, item := range lista {
		fmt.Println(item)
	}
}

// textoAlerta adapta una alerta a fmt.Stringer para imprimirla con imprimir.
type textoAlerta productos.Alerta

func (a textoAlerta) String() string {
	return fmt.Sprintf("%s %s: %.2f %s (mínimo %.2f)", a.Momento.Format("15:04:05"), a.Producto, a.Stock, a.Unidad, a.Minimo)
}

func alertasComoTexto(alertas []productos.Alerta) []textoAlerta {
	lista := make([]textoAlerta, len(alertas))
	for i, a := range alertas {
		lista[i] = textoAlerta(a)
	}
	return lista
}
