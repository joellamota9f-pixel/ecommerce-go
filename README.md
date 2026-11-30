# Sistema de gestión E-commerce en Go

Proyecto académico de Programación Orientada a Objetos. Permite administrar un catálogo de productos, crear pedidos, calcular descuentos e impuestos y consultar reportes de inventario desde una interfaz de consola.

## Requisitos

- Go 1.23 o superior.
- Terminal o Visual Studio Code con la extensión oficial de Go (opcional).

## Estructura

```text
ecommerce-go/
├── catalogo/
│   ├── catalogo.go
│   └── catalogo_test.go
├── pedidos/
│   ├── pedidos.go
│   └── pedidos_test.go
├── reportes/
│   ├── reportes.go
│   └── reportes_test.go
├── docs/
│   ├── Aprendizaje Autónomo 2 Desarrollo del Sistemas de Gestión.pdf
├── go.mod
├── main.go
└── README.md
```

## Ejecución

Desde la carpeta raíz del proyecto:

```bash
go run .
```

## Pruebas

Ejecutar todas las pruebas:

```bash
go test ./...
```

Ejecutar las pruebas mostrando cada caso:

```bash
go test -v ./...
```

Comprobar formato y posibles problemas básicos:

```bash
gofmt -w .
go vet ./...
```

## Funcionalidades

1. Agregar productos con validación de ID, nombre, precio y stock.
2. Listar todos los productos.
3. Buscar productos por una parte de su nombre, sin distinguir mayúsculas.
4. Crear pedidos y descontar el inventario.
5. Calcular subtotal, descuento del 10 % cuando corresponde e IVA del 15 %.
6. Consultar productos con stock bajo (tres unidades o menos).
7. Calcular el valor total del inventario.

## Conceptos de la unidad aplicados

- **Structs:** `Producto`, `Catalogo`, `Item`, `Pedido` y `consola`.
- **Métodos y funciones:** operaciones asociadas a productos, catálogo, pedidos y reportes.
- **Constructores:** `NuevoProducto`, `Nuevo`, `NuevoPedido`, `NuevoDescuento` y `NuevoIVA`.
- **Encapsulación:** campos privados y acceso controlado mediante getters y setters.
- **Manejo de errores:** errores propios y propagación mediante `error` y `errors.Is`.
- **Interfaces:** `Regla`, `Listador` y la interfaz estándar `fmt.Stringer` implementada por `Producto`.
- **Pruebas:** pruebas unitarias para validaciones, operaciones, reglas de precio y reportes.

## Reglas del sistema

- El ID debe ser mayor que cero y no puede repetirse en el catálogo.
- El nombre no puede estar vacío.
- El precio debe ser positivo y finito.
- El stock no puede ser negativo.
- Una cantidad solicitada debe ser positiva y no superar el stock.
- El pedido inicia como `pendiente`, pasa a `pagado` y después a `enviado`.
- No se permite modificar los artículos de un pedido que ya avanzó de su estado pendiente.
