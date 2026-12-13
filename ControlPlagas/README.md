# PlagaControl

Sistema de gestión de servicios de control de plagas, escrito en Go, con menú de consola, **servicios web REST en JSON** y un panel web.

| | |
|---|---|
| **Estudiante** | Angel Gabriel Jara Elizalde (trabajo individual) |
| **Asignatura** | Programación Orientada a Objetos (Go) · UIDE · 1-CIB-3A |
| **Facilitador** | Carlos Arévalo |
| **Entrega** | Proyecto integrador final · Unidades 1 a 4 · diciembre de 2026 |
| **Requisitos** | Go 1.22 o superior · solo librería estándar |

## Objetivo

Organizar la operación de una empresa de control de plagas: registrar clientes y técnicos, programar órdenes de servicio y calcular su costo, controlar el inventario de productos químicos con alertas de desabastecimiento, programar inspecciones con la entrega de su informe técnico, y medir la calidad del servicio con indicadores. Toda la información puede consultarse y modificarse desde otros sistemas mediante servicios web con JSON.

## Funcionalidades principales

- **Clientes**: registro con validación de RUC (13 dígitos), teléfono y tipo (residencial, comercial, industrial); consulta, actualización de contacto y baja. No se puede dar de baja un cliente con servicios pendientes.
- **Técnicos**: registro con cédula y especialidad (rastreros, voladores, roedores o general); activación y desactivación.
- **Órdenes de servicio**: control de rastreros, de insectos voladores y de roedores. Cada tipo calcula su costo con su propia fórmula (polimorfismo). Solo se asigna un técnico activo con la especialidad correcta. Ciclo de estados: programado → en curso → finalizado, o programado → cancelado.
- **Inventario**: productos con registro sanitario, stock y stock mínimo; ingresos y consumos; alerta automática cuando un producto llega a su mínimo.
- **Inspecciones**: visita programada, resultado (conforme o no conforme con hallazgos) y entrega del informe técnico dentro de 5 días.
- **Indicadores**: clientes, técnicos activos, servicios por estado, ingresos, productos por reponer, % de inspecciones conformes y % de informes entregados a tiempo. Se calculan en paralelo con goroutines.
- **Panel web** en `http://localhost:8080` que consume la API. Tiene pestañas de operaciones para registrar y modificar clientes, técnicos, servicios (programar, cotizar, asignar técnico, cambiar estado), productos (registro, compras y consumos) e inspecciones (programar, resultado e informe), y tablas con todos los datos.

## Cómo ejecutarlo

```bash
go run .                    # servidor web + menú de consola (modo "ambos")
go run . -modo=web          # solo el servidor web
go run . -modo=consola      # solo el menú
go run . -modo=web -v       # registra cada petición en la consola
go run . -puerto=9090       # otro puerto
go run . -sin-ejemplos      # arranca sin datos de ejemplo
```

Luego abra `http://localhost:8080` para ver el panel, o pruebe la API:

```bash
curl http://localhost:8080/api/indicadores
bash demo/demo.sh           # recorre todos los servicios web con curl
```

## Pruebas

```bash
go test ./...               # pruebas unitarias y de servicios web
go test -race ./...         # además detecta carreras de datos entre goroutines
go test -cover ./...        # porcentaje de código probado
```

Hay 67 pruebas en 8 paquetes. Las de `api/api_test.go` levantan el servidor con `net/http/httptest` y comprueban el código HTTP de 37 peticiones, incluidos los errores.

## Servicios web (API REST)

Todas las respuestas son JSON. Los errores devuelven `{"error": "...", "campo": "..."}` con el código adecuado: **400** dato inválido, **404** no encontrado, **409** conflicto con el estado actual.

| # | Método | Ruta | Qué hace |
|---|---|---|---|
| 1 | GET | `/api/clientes?tipo=comercial` | Lista clientes (filtro opcional por tipo) |
| 2 | POST | `/api/clientes` | Registra un cliente |
| 3 | GET | `/api/clientes/{id}` | Cliente con sus servicios, inspecciones e indicadores |
| 4 | PUT | `/api/clientes/{id}` | Actualiza teléfono y/o dirección |
| 5 | DELETE | `/api/clientes/{id}` | Da de baja (409 si tiene servicios pendientes) |
| 6 | GET | `/api/tecnicos?activos=true` | Lista técnicos |
| 7 | POST | `/api/tecnicos` | Registra un técnico |
| 8 | PUT | `/api/tecnicos/{id}/estado` | Activa o desactiva un técnico |
| 9 | GET | `/api/servicios/tipos` | Tipos de servicio (recorre la interfaz `TipoServicio`) |
| 10 | GET | `/api/servicios/cotizacion?tipo=roedores&m2=800` | Cotiza sin crear la orden |
| 11 | GET | `/api/servicios?fecha=&cliente=&estado=` | Lista órdenes con filtros |
| 12 | POST | `/api/servicios` | Programa una orden (verifica cliente, técnico y especialidad) |
| 13 | GET | `/api/servicios/{id}` | Consulta una orden |
| 14 | PUT | `/api/servicios/{id}/tecnico` | Asigna técnico |
| 15 | PUT | `/api/servicios/{id}/estado` | Cambia el estado (valida la transición) |
| 16 | GET | `/api/productos?reponer=true` | Inventario con nivel de stock |
| 17 | POST | `/api/productos` | Registra un producto |
| 18 | POST | `/api/productos/{id}/ingresos` | Ingreso de stock (compra) |
| 19 | POST | `/api/productos/{id}/consumos` | Consumo; avisa si hay que reponer |
| 20 | GET | `/api/alertas` | Historial de alertas que guardó la goroutine monitor |
| 21 | GET | `/api/inspecciones?pendientes=true&no_conformes=true` | Lista inspecciones |
| 22 | POST | `/api/inspecciones` | Programa una inspección |
| 23 | PUT | `/api/inspecciones/{id}/resultado` | Registra el resultado de la visita |
| 24 | PUT | `/api/inspecciones/{id}/informe` | Registra la entrega del informe |
| 25 | GET | `/api/indicadores` | Indicadores calculados en paralelo |
| 26 | GET | `/api/estado` | Comprueba que el servidor responde |

Ejemplo, programar un servicio:

```bash
curl -X POST http://localhost:8080/api/servicios \
  -H "Content-Type: application/json" \
  -d '{"id_cliente":3,"tipo":"roedores","fecha":"2026-12-22","area_m2":1200,"id_tecnico":2}'
```

```json
{
  "id": 5,
  "id_cliente": 3,
  "tipo": "roedores",
  "nombre_tipo": "Control de roedores",
  "fecha": "2026-12-22",
  "area_m2": 1200,
  "costo_usd": 522,
  "id_tecnico": 2,
  "estado": "programado"
}
```

## Cómo integra las 4 unidades

| Unidad | Tema | Dónde está en el código |
|---|---|---|
| 1. Programación con Go | Sintaxis, condicionales, ciclos | `validar/`, `menu.go` (bucle del menú, `switch` de niveles de stock y transiciones) |
| | Funciones y paquetes | 10 paquetes propios; funciones como valores (`menu.go` guarda cada opción con su función; `movimientoDeStock` recibe la operación) |
| 2. Estructuras de datos y objetos | Arrays, slices, maps | Repositorios con `map[int]*T`; listas con slices ordenadas con `sort.Slice` |
| | Structs, métodos, constructores | `Cliente`, `Tecnico`, `Orden`, `Producto`, `Inspeccion` con constructores `NuevoCliente`, `NuevaOrden`… |
| 3. POO | Encapsulación y setters | Campos privados; getters y setters que validan (`SetTelefono`, `SetTipo`…). Los repositorios entregan copias |
| | Manejo de errores | Paquete `errores`: `ErrorValidacion`, `ErrorNoEncontrado`, `ErrorConflicto`, con `errors.Is` y `errors.As` |
| | Interfaces y polimorfismo | `TipoServicio` con tres implementaciones (`ControlRastreros`, `ControlVoladores`, `ControlRoedores`); `fmt.Stringer` + función genérica `imprimir`; `json.Marshaler`; `http.Handler` |
| 4. Concurrencia, testing y web | Goroutines y canales | Servidor web en una goroutine; alertas de stock por un `chan` que escucha una goroutine monitor; indicadores calculados en 4 goroutines que envían su parte por un canal; `sync.RWMutex` en los repositorios |
| | Servicios web | `net/http` con 26 rutas REST (`api/`) |
| | Serialización | `encoding/json`: `MarshalJSON` propio por entidad, `json.Decoder` para leer peticiones |
| | Testing | `go test` en 8 paquetes, pruebas de tabla, `httptest` y `-race` |

## Estructura del proyecto

```
controlplagas/
├── main.go                 ← arranque: modo web, consola o ambos; apagado ordenado
├── menu.go                 ← menú de consola (19 opciones)
├── errores/                ← tipos de error propios
├── validar/                ← validación de datos de entrada
├── clientes/               ← struct Cliente + repositorio
├── tecnicos/               ← struct Tecnico + repositorio
├── servicios/
│   ├── tipos.go            ← interfaz TipoServicio y sus 3 implementaciones
│   └── orden.go            ← struct Orden, estados y repositorio
├── productos/              ← struct Producto, repositorio y canal de alertas
├── inspecciones/           ← struct Inspeccion, plazos e indicadores
├── sistema/                ← une los módulos, goroutine de alertas, indicadores concurrentes, datos de ejemplo
├── api/
│   ├── servidor.go         ← rutas y http.Handler
│   ├── manejadores.go      ← un manejador por servicio web
│   ├── respuestas.go       ← JSON de respuesta y códigos de error
│   └── web/                ← panel (HTML + JS), embebido en el ejecutable
└── demo/demo.sh            ← recorrido de la API con curl
```

Los paquetes de cada módulo no se importan entre sí: `sistema` es el único que los conoce y coordina (por ejemplo, verifica el cliente y el técnico antes de crear una orden). Así no hay dependencias circulares, que Go no permite.

## Seguridad

- Toda entrada se valida antes de guardarse: textos obligatorios con largo máximo, cédula y RUC solo con dígitos, fechas reales, cantidades sin negativos, `NaN` ni infinitos.
- La API rechaza cuerpos de más de 64 KB, campos JSON desconocidos y JSON con basura al final.
- Cabeceras de seguridad en cada respuesta (`X-Content-Type-Options`, `X-Frame-Options`, `Content-Security-Policy`).
- El servidor tiene tiempos límite de lectura y escritura.
- El panel escribe los datos con `textContent` y nunca con `innerHTML`, para evitar XSS.
- Los errores internos no exponen detalles del servidor.

## Limitaciones

- Los datos viven en memoria: se pierden al cerrar el programa.
- No hay usuarios, contraseñas ni roles: cualquiera que alcance el puerto puede usar la API. Antes de exponerla en red haría falta autenticación y HTTPS.
- Fuera de alcance: facturación, rutas y GPS, aplicación móvil.

## Paquetes utilizados

Solo la librería estándar de Go: `net/http`, `net/http/httptest`, `encoding/json`, `embed`, `sync`, `context`, `os/signal`, `errors`, `fmt`, `strings`, `strconv`, `sort`, `math`, `time`, `bufio`, `flag`, `log` y `testing`. No se usan paquetes de terceros.
