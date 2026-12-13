// PlagaControl: sistema de gestión de servicios de control de plagas.
//
// El programa puede correr de tres formas (bandera -modo):
//
//	ambos   (por defecto) servidor web y menú de consola a la vez
//	web     solo el servidor web con el panel y los servicios REST
//	consola solo el menú de consola
//
// En modo "ambos" el servidor corre en una goroutine y el menú en la
// goroutine principal. Los dos usan el mismo *sistema.Sistema: lo que se
// registra en la consola aparece en el panel web y al revés.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"controlplagas/api"
	"controlplagas/productos"
	"controlplagas/sistema"
)

func main() {
	modo := flag.String("modo", "ambos", "ambos, web o consola")
	puerto := flag.Int("puerto", 8080, "puerto del servidor web")
	detalle := flag.Bool("v", false, "registrar cada petición web en la consola")
	sinEjemplos := flag.Bool("sin-ejemplos", false, "arrancar sin datos de ejemplo")
	flag.Parse()

	if *modo != "ambos" && *modo != "web" && *modo != "consola" {
		fmt.Fprintln(os.Stderr, "modo no válido: use ambos, web o consola")
		os.Exit(2)
	}

	fmt.Println("=== PlagaControl · Gestión de servicios de control de plagas ===")

	// Con el menú activo, cada alerta de stock se imprime en la consola.
	var avisar func(productos.Alerta)
	if *modo != "web" {
		avisar = func(a productos.Alerta) {
			fmt.Printf("\n[ALERTA] %s: quedan %.2f %s (mínimo %.2f)\n", a.Producto, a.Stock, a.Unidad, a.Minimo)
		}
	}
	sis := sistema.Nuevo(avisar)
	defer sis.Cerrar()

	if !*sinEjemplos {
		if err := sis.CargarDatosDeEjemplo(); err != nil {
			fmt.Fprintln(os.Stderr, "No se cargaron los datos de ejemplo:", err)
		} else {
			fmt.Println("Datos de ejemplo cargados.")
		}
	}

	// Ctrl+C cancela este contexto y el servidor se apaga ordenadamente.
	ctx, detener := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer detener()

	var servidor *http.Server
	erroresServidor := make(chan error, 1)
	if *modo != "consola" {
		var registro *log.Logger
		if *detalle {
			registro = log.New(os.Stdout, "[web] ", log.LstdFlags)
		}
		servidor = api.NuevoHTTPServer(fmt.Sprintf(":%d", *puerto), api.NuevoServidor(sis, registro))
		go func() { // el servidor web corre en su propia goroutine
			if err := servidor.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				erroresServidor <- err
			}
		}()
		fmt.Printf("Panel web y servicios REST en http://localhost:%d  (API en /api/...)\n", *puerto)
	}

	if *modo == "web" {
		fmt.Println("Presione Ctrl+C para detener el servidor.")
	} else {
		menuTermino := make(chan struct{})
		go func() {
			ejecutarMenu(sis)
			close(menuTermino)
		}()
		select {
		case <-menuTermino:
			if *modo == "ambos" && entradaCerrada {
				fmt.Println("\nLa consola se cerró; el servidor web sigue activo. Ctrl+C para detenerlo.")
				break
			}
			detener() // el usuario eligió "0. Salir"
		case <-ctx.Done():
		case err := <-erroresServidor:
			fmt.Fprintln(os.Stderr, "Error del servidor web:", err)
			os.Exit(1)
		}
	}

	select {
	case <-ctx.Done():
	case err := <-erroresServidor:
		fmt.Fprintln(os.Stderr, "Error del servidor web:", err)
		os.Exit(1)
	}

	if servidor != nil {
		apagar, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelar()
		servidor.Shutdown(apagar)
	}
	fmt.Println("Hasta pronto.")
}
