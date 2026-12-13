package catalogo

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// Errores propios del paquete ("sentinel errors"). Quien llame a las
// funciones puede comparar con errors.Is para saber qué pasó exactamente.
var (
	ErrDatoInvalido      = errors.New("dato de producto inválido")
	ErrNoEncontrado      = errors.New("producto no encontrado")
	ErrIDDuplicado       = errors.New("ya existe un producto con ese ID")
	ErrStockInsuficiente = errors.New("stock insuficiente")
)

// Producto representa un artículo de la tienda.
// Sus campos empiezan con minúscula, por lo que son PRIVADOS: solo se pueden
// leer con los getters y modificar con métodos que validan los datos.
type Producto struct {
	id     int
	nombre string
	precio float64
	stock  int
}

// NuevoProducto es el constructor: es la única forma de crear un Producto
// válido desde otros paquetes, porque valida cada dato antes de guardarlo.
func NuevoProducto(id int, nombre string, precio float64, stock int) (*Producto, error) {
	nombre = strings.TrimSpace(nombre)
	switch {
	case id <= 0:
		return nil, fmt.Errorf("%w: el ID debe ser mayor que 0", ErrDatoInvalido)
	case nombre == "":
		return nil, fmt.Errorf("%w: el nombre no puede estar vacío", ErrDatoInvalido)
	case precio <= 0 || math.IsNaN(precio) || math.IsInf(precio, 0):
		return nil, fmt.Errorf("%w: el precio debe ser mayor que 0", ErrDatoInvalido)
	case stock < 0:
		return nil, fmt.Errorf("%w: el stock no puede ser negativo", ErrDatoInvalido)
	}
	return &Producto{id: id, nombre: nombre, precio: precio, stock: stock}, nil
}

// Getters: permiten LEER los datos privados sin exponer directamente los campos.
func (p *Producto) ID() int         { return p.id }
func (p *Producto) Nombre() string  { return p.nombre }
func (p *Producto) Precio() float64 { return p.precio }
func (p *Producto) Stock() int      { return p.stock }

// SetNombre modifica el nombre después de validar que no esté vacío.
func (p *Producto) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return fmt.Errorf("%w: el nombre no puede estar vacío", ErrDatoInvalido)
	}
	p.nombre = nombre
	return nil
}

// SetPrecio modifica el precio y rechaza valores no positivos o no finitos.
func (p *Producto) SetPrecio(precio float64) error {
	if precio <= 0 || math.IsNaN(precio) || math.IsInf(precio, 0) {
		return fmt.Errorf("%w: el precio debe ser un número positivo y finito", ErrDatoInvalido)
	}
	p.precio = precio
	return nil
}

// SetStock permite actualizar el inventario sin aceptar cantidades negativas.
func (p *Producto) SetStock(stock int) error {
	if stock < 0 {
		return fmt.Errorf("%w: el stock no puede ser negativo", ErrDatoInvalido)
	}
	p.stock = stock
	return nil
}

// DescontarStock resta unidades al stock. Es el único camino para bajar el
// stock, así que aquí se garantiza que nunca quede negativo.
func (p *Producto) DescontarStock(cantidad int) error {
	if cantidad <= 0 {
		return fmt.Errorf("%w: la cantidad debe ser mayor que 0", ErrDatoInvalido)
	}
	if cantidad > p.stock {
		return fmt.Errorf("%w: se pidieron %d y solo hay %d de %q",
			ErrStockInsuficiente, cantidad, p.stock, p.nombre)
	}
	p.stock -= cantidad
	return nil
}

// String implementa la interfaz fmt.Stringer: así fmt.Println(producto)
// muestra el texto que definimos aquí.
func (p *Producto) String() string {
	return fmt.Sprintf("%d | %s | $%.2f | stock: %d", p.id, p.nombre, p.precio, p.stock)
}

// Catalogo guarda la lista de productos. La lista es privada: nadie fuera del
// paquete puede agregar o quitar productos saltándose las validaciones.
type Catalogo struct {
	productos []*Producto
}

// Nuevo crea un catálogo vacío.
func Nuevo() *Catalogo {
	return &Catalogo{}
}

// Agregar añade un producto. Devuelve error si es nil o si el ID ya existe.
func (c *Catalogo) Agregar(p *Producto) error {
	if p == nil {
		return fmt.Errorf("%w: producto nulo", ErrDatoInvalido)
	}
	if _, err := c.BuscarPorID(p.ID()); err == nil {
		return fmt.Errorf("%w (ID %d)", ErrIDDuplicado, p.ID())
	}
	c.productos = append(c.productos, p)
	return nil
}

// Listar devuelve una COPIA de la lista, para que quien la reciba no pueda
// alterar el slice interno del catálogo (por ejemplo, borrando elementos).
func (c *Catalogo) Listar() []*Producto {
	copia := make([]*Producto, len(c.productos))
	copy(copia, c.productos)
	return copia
}

// Filtrar es una función de orden superior (Unidad 1): recibe la condición.
func (c *Catalogo) Filtrar(cond func(*Producto) bool) []*Producto {
	resultado := []*Producto{}
	for _, p := range c.productos {
		if cond(p) {
			resultado = append(resultado, p)
		}
	}
	return resultado
}

// Buscar devuelve los productos cuyo nombre contiene el texto, sin distinguir
// mayúsculas de minúsculas.
func (c *Catalogo) Buscar(texto string) []*Producto {
	texto = strings.ToLower(strings.TrimSpace(texto))
	return c.Filtrar(func(p *Producto) bool {
		return strings.Contains(strings.ToLower(p.nombre), texto)
	})
}

// BuscarPorID devuelve el producto o ErrNoEncontrado si no existe.
func (c *Catalogo) BuscarPorID(id int) (*Producto, error) {
	for _, p := range c.productos {
		if p.id == id {
			return p, nil
		}
	}
	return nil, fmt.Errorf("%w (ID %d)", ErrNoEncontrado, id)
}

// Eliminar quita un producto del catálogo por su ID (lo usa el servicio web
// DELETE /api/productos/{id}). Devuelve ErrNoEncontrado si no existe.
func (c *Catalogo) Eliminar(id int) error {
	for i, p := range c.productos {
		if p.id == id {
			c.productos = append(c.productos[:i], c.productos[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("%w (ID %d)", ErrNoEncontrado, id)
}
