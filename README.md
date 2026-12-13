# Sistema de gestión E-commerce en Go

Proyecto integrador de **Programación Orientada a Objetos**. Permite administrar un catálogo de productos, crear pedidos, calcular descuentos e impuestos y consultar reportes de inventario, tanto desde un **menú de consola** como mediante **13 servicios web con serialización JSON**.

| | |
|---|---|
| **Integrante** | Pedro Joel Lamota Mena (trabajo individual) |
| **Universidad** | Universidad Internacional del Ecuador (UIDE), Ingeniería en Ciberseguridad |
| **Docente** | Ing. Carlos Andrés Arévalo Torres |
| **Asignatura** | Programación Orientada a Objetos |
| **Repositorio** | https://github.com/joellamota9f-pixel/ecommerce-go |
| **Fecha** | 10 de diciembre de 2026 |

## Objetivo del programa

Gestionar el catálogo, los pedidos y los reportes de una tienda en línea, y ofrecer esas operaciones como una API web (REST + JSON) que pueda consumir cualquier aplicación (web, móvil u otro sistema), integrando los conocimientos de las 4 unidades de la asignatura.

## Requisitos

- Go 1.23 o superior.
- Terminal o Visual Studio Code con la extensión oficial de Go (opcional).

## Estructura

```text
ecommerce-go/
├── api/
│   ├── servidor.go          # servicios web (rutas, JSON, errores -> códigos HTTP)
│   └── servidor_test.go
├── catalogo/
│   ├── catalogo.go
│   ├── catalogo_test.go
│   └── catalogo_eliminar_test.go
├── pedidos/
│   ├── pedidos.go
│   └── pedidos_test.go
├── reportes/
│   ├── reportes.go
│   └── reportes_test.go
├── docs/
│   └── Aprendizaje Autónomo 2 Desarrollo del Sistemas de Gestión.pdf
├── go.mod
├── main.go                  # menú de consola
├── web.go                   # arranque de los servicios web
├── pruebas.sh               # peticiones curl para demostrar los servicios
└── README.md
```

## Ejecución

Desde la carpeta raíz del proyecto:

```bash
go run .                 # menú de consola
go run . -web            # servicios web en http://localhost:8080
go run . -web -puerto 9000
```

Con el servidor web activo, en otra terminal:

```bash
bash pruebas.sh          # prueba los 13 servicios y 2 errores controlados
```

## Pruebas

```bash
go test ./...            # ejecuta todas las pruebas
go test -v ./...         # muestra cada caso
gofmt -w .
go vet ./...
```

## Funcionalidades

1. Agregar productos con validación de ID, nombre, precio y stock.
2. Listar todos los productos y buscarlos por una parte del nombre (sin distinguir mayúsculas).
3. Actualizar y eliminar productos.
4. Crear pedidos y descontar el inventario (si una línea falla, el stock se restaura).
5. Calcular subtotal, descuento del 10 % cuando el subtotal supera 100 e IVA del 15 %.
6. Controlar el ciclo de estados del pedido: pendiente, pagado y enviado.
7. Consultar productos con stock bajo, valor total del inventario y pedidos por estado.
8. Exponer todo lo anterior como servicios web en JSON.

## Servicios web (JSON)

| # | Método y ruta | Descripción | Códigos |
|---|---|---|---|
| 1 | `GET /api/salud` | Estado del servicio | 200 |
| 2 | `GET /api/productos` (`?buscar=texto`) | Lista o busca productos | 200 |
| 3 | `GET /api/productos/{id}` | Un producto | 200, 404 |
| 4 | `POST /api/productos` | Crear producto | 201, 400, 409 |
| 5 | `PUT /api/productos/{id}` | Actualizar nombre, precio y stock | 200, 400, 404 |
| 6 | `DELETE /api/productos/{id}` | Eliminar producto | 204, 404 |
| 7 | `POST /api/pedidos` | Crear pedido (descuenta stock) | 201, 400, 404, 409 |
| 8 | `GET /api/pedidos` | Lista de pedidos | 200 |
| 9 | `GET /api/pedidos/{id}` | Un pedido con subtotal, reglas y total | 200, 404 |
| 10 | `POST /api/pedidos/{id}/avanzar` | pendiente → pagado → enviado | 200, 404, 409 |
| 11 | `GET /api/reportes/stock-bajo` (`?limite=3`) | Productos con stock bajo | 200, 400 |
| 12 | `GET /api/reportes/valor-inventario` | Valor total del inventario | 200 |
| 13 | `GET /api/reportes/pedidos-por-estado` | Pedidos por estado e ingresos cobrados | 200 |

### Ejemplo

```bash
curl -X POST http://localhost:8080/api/pedidos \
  -d '{"cliente":"Ana Pérez","items":[{"producto_id":1,"cantidad":2}]}'
```

```json
{
  "id": 1,
  "cliente": "Ana Pérez",
  "estado": "pendiente",
  "items": [{"nombre": "Laptop", "precio_unitario": 650, "cantidad": 2}],
  "subtotal": 1300,
  "reglas": "descuento 10% + IVA 15%",
  "total": 1345.5
}
```

Errores controlados: `404` producto o pedido inexistente, `400` datos inválidos o JSON mal formado, `409` stock insuficiente, ID duplicado o estado que ya no puede avanzar.

## Conceptos aplicados por unidad

- **Unidad 1 (fundamentos y programación funcional):** `Catalogo.Filtrar` recibe una función como condición; constantes de negocio (`UmbralDescuento`, `TasaIVA`).
- **Unidad 2 (structs, métodos, colecciones):** `Producto`, `Catalogo`, `Item`, `Pedido`; slices `[]*Producto` y `[]Item`; mapas en el servidor web.
- **Unidad 3 (POO):**
  - Encapsulación: campos privados con getters y setters que validan.
  - Constructores: `NuevoProducto`, `Nuevo`, `NuevoPedido`, `NuevoDescuento`, `NuevoIVA`.
  - Manejo de errores: errores propios con `errors.Is` y `%w`.
  - Interfaces: `Regla`, `Listador` y `fmt.Stringer`.
  - Comentarios en las funciones más complejas.
- **Unidad 4 (servicios web):** paquete `api` con `net/http`, serialización JSON (`encoding/json`) mediante DTOs, middleware de registro y traducción de errores a códigos HTTP.
- **Pruebas:** pruebas unitarias en los cuatro paquetes (`go test ./...`).

## Reglas del sistema

- El ID debe ser mayor que cero y no puede repetirse en el catálogo.
- El nombre no puede estar vacío.
- El precio debe ser positivo y finito.
- El stock no puede ser negativo.
- Una cantidad solicitada debe ser positiva y no superar el stock.
- El pedido inicia como `pendiente`, pasa a `pagado` y después a `enviado`.
- No se permite modificar los artículos de un pedido que ya avanzó de su estado pendiente.

## Limitaciones y mejoras futuras

- Los datos se guardan en memoria y se pierden al cerrar el programa.
- No hay autenticación (JWT) ni HTTPS.
- Faltan persistencia en base de datos, historial de pedidos, paginación y una interfaz gráfica o web.
