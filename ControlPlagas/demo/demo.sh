#!/usr/bin/env bash
# Recorrido de los servicios web de PlagaControl con curl.
# Uso: primero "go run . -modo=web" en otra terminal, luego "bash demo/demo.sh".
# Con jq instalado, la salida se ve con colores: bash demo/demo.sh | jq

URL="${URL:-http://localhost:8080}"
paso=0

llamar() { # llamar MÉTODO RUTA [JSON]
  paso=$((paso + 1))
  echo
  echo "### $paso. $1 $2 ${3:-}"
  if [ -n "${3:-}" ]; then
    curl -s -w '\n(HTTP %{http_code})\n' -X "$1" "$URL$2" -H 'Content-Type: application/json' -d "$3"
  else
    curl -s -w '\n(HTTP %{http_code})\n' -X "$1" "$URL$2"
  fi
  sleep "${PAUSA:-0}"
}

# Clientes
llamar GET    /api/clientes
llamar POST   /api/clientes '{"nombre":"Hotel Quito","ruc":"1790011122001","telefono":"022544600","direccion":"Av. González Suárez","tipo":"comercial"}'
llamar POST   /api/clientes '{"nombre":"","ruc":"123","telefono":"1","direccion":"","tipo":"otro"}'   # 400: datos inválidos
llamar GET    /api/clientes/3
llamar PUT    /api/clientes/2 '{"telefono":"0991234567"}'
llamar DELETE /api/clientes/4                                                                       # 409: tiene un servicio pendiente

# Técnicos
llamar GET    "/api/tecnicos?activos=true"
llamar POST   /api/tecnicos '{"nombre":"Rosa Vega","cedula":"1755544433","especialidad":"voladores"}'

# Servicios: polimorfismo en el cálculo del costo
llamar GET    /api/servicios/tipos
llamar GET    "/api/servicios/cotizacion?tipo=rastreros&m2=500"
llamar GET    "/api/servicios/cotizacion?tipo=voladores&m2=500"
llamar GET    "/api/servicios/cotizacion?tipo=roedores&m2=500"
llamar POST   /api/servicios '{"id_cliente":5,"tipo":"voladores","fecha":"2026-12-20","area_m2":400,"id_tecnico":4}'
llamar POST   /api/servicios '{"id_cliente":1,"tipo":"rastreros","fecha":"2026-12-20","area_m2":100,"id_tecnico":2}' # 409: especialidad
llamar PUT    /api/servicios/4/tecnico '{"id_tecnico":1}'
llamar PUT    /api/servicios/4/estado '{"estado":"en curso"}'
llamar PUT    /api/servicios/4/estado '{"estado":"finalizado"}'
llamar GET    "/api/servicios?fecha=2026-12-16"

# Inventario y alertas (canal + goroutine)
llamar GET    /api/productos
llamar POST   /api/productos/1/consumos '{"cantidad":7}'      # baja del mínimo: alerta
llamar POST   /api/productos/3/consumos '{"cantidad":500}'    # 409: stock insuficiente
llamar POST   /api/productos/2/ingresos '{"cantidad":10}'
llamar GET    /api/alertas

# Inspecciones
llamar POST   /api/inspecciones '{"id_cliente":5,"fecha_visita":"2026-12-21"}'
llamar PUT    /api/inspecciones/4/resultado '{"conforme":false,"hallazgos":"Excremento de roedor junto a pallets"}'
llamar PUT    /api/inspecciones/2/informe '{"fecha_entrega":"2026-12-06"}'
llamar GET    "/api/inspecciones?pendientes=true"

# Indicadores (calculados en paralelo con goroutines)
llamar GET    /api/indicadores
