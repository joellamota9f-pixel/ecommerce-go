package pedidos

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"ecommerce-go/catalogo"
)

// Valores de negocio como constantes: se cambian en un solo lugar.
const (
	UmbralDescuento     = 100.0 // subtotal desde el cual se aplica descuento
	PorcentajeDescuento = 10.0
	TasaIVA             = 15.0
)

// Errores propios del paquete.
var (
	ErrPedidoVacio        = errors.New("el pedido no tiene productos")
	ErrEstadoFinal        = errors.New("el pedido ya está en su estado final")
	ErrPedidoNoPendiente  = errors.New("solo se pueden agregar artículos a un pedido pendiente")
	ErrPorcentajeInvalido = errors.New("el porcentaje debe estar entre 0 y 100")
)

// Estado indica en qué etapa está un pedido.
type Estado string

const (
	Pendiente Estado = "pendiente"
	Pagado    Estado = "pagado"
	Enviado   Estado = "enviado"
)

// Regla es una INTERFACE: cualquier tipo que tenga estos dos métodos puede
// usarse como regla de precio (descuento, IVA, envío gratis, cupón...).
// Así se agregan reglas nuevas sin modificar el código existente.
type Regla interface {
	Aplicar(total float64) float64
	Descripcion() string
}

// descuento e iva son tipos privados: desde fuera solo se crean con sus
// constructores, que validan el porcentaje.
type descuento struct{ porcentaje float64 }
type iva struct{ tasa float64 }

// NuevoDescuento crea una regla que resta un porcentaje al total.
func NuevoDescuento(porcentaje float64) (Regla, error) {
	if porcentaje < 0 || porcentaje > 100 || math.IsNaN(porcentaje) || math.IsInf(porcentaje, 0) {
		return nil, fmt.Errorf("%w (recibido %.2f)", ErrPorcentajeInvalido, porcentaje)
	}
	return descuento{porcentaje: porcentaje}, nil
}

// NuevoIVA crea una regla que suma un porcentaje de impuesto al total.
func NuevoIVA(tasa float64) (Regla, error) {
	if tasa < 0 || tasa > 100 || math.IsNaN(tasa) || math.IsInf(tasa, 0) {
		return nil, fmt.Errorf("%w (recibido %.2f)", ErrPorcentajeInvalido, tasa)
	}
	return iva{tasa: tasa}, nil
}

func (d descuento) Aplicar(total float64) float64 { return total - total*d.porcentaje/100 }
func (d descuento) Descripcion() string           { return fmt.Sprintf("descuento %.0f%%", d.porcentaje) }
func (i iva) Aplicar(total float64) float64       { return total + total*i.tasa/100 }
func (i iva) Descripcion() string                 { return fmt.Sprintf("IVA %.0f%%", i.tasa) }

// compuesta aplica varias reglas en orden. Como también cumple la interfaz
// Regla, se puede usar en cualquier lugar donde se espere una regla.
type compuesta []Regla

func (c compuesta) Aplicar(total float64) float64 {
	for _, r := range c {
		total = r.Aplicar(total) // la salida de una regla es la entrada de la siguiente
	}
	return total
}

func (c compuesta) Descripcion() string {
	partes := make([]string, len(c))
	for i, r := range c {
		partes[i] = r.Descripcion()
	}
	return strings.Join(partes, " + ")
}

// Componer une varias reglas en una sola, aplicándolas en orden.
func Componer(reglas ...Regla) Regla {
	// Se copia el slice para que cambios externos no afecten a la regla.
	return compuesta(append([]Regla(nil), reglas...))
}

// ReglaPorDefecto decide qué reglas aplicar según el subtotal:
// si supera el umbral hay descuento y luego IVA; si no, solo IVA.
func ReglaPorDefecto(subtotal float64) (Regla, error) {
	impuesto, err := NuevoIVA(TasaIVA)
	if err != nil {
		return nil, err
	}
	if subtotal <= UmbralDescuento {
		return impuesto, nil
	}
	desc, err := NuevoDescuento(PorcentajeDescuento)
	if err != nil {
		return nil, err
	}
	return Componer(desc, impuesto), nil
}

// Item es una línea del pedido. Guarda una "foto" del nombre y del precio al
// momento de la compra: si el precio del producto cambia después, el pedido
// ya hecho no se altera.
type Item struct {
	nombre         string
	precioUnitario float64
	cantidad       int
}

func (i Item) Nombre() string          { return i.nombre }
func (i Item) PrecioUnitario() float64 { return i.precioUnitario }
func (i Item) Cantidad() int           { return i.cantidad }

// Pedido agrupa los items y su estado. Ambos campos son privados.
type Pedido struct {
	items  []Item
	estado Estado
}

// NuevoPedido crea un pedido vacío en estado pendiente.
func NuevoPedido() *Pedido {
	return &Pedido{estado: Pendiente}
}

// AgregarItem descuenta el stock del producto y añade la línea al pedido.
// Si el descuento de stock falla, el pedido no cambia.
func (p *Pedido) AgregarItem(prod *catalogo.Producto, cantidad int) error {
	if p.estado != Pendiente {
		return fmt.Errorf("%w (%s)", ErrPedidoNoPendiente, p.estado)
	}
	if prod == nil {
		return fmt.Errorf("%w", catalogo.ErrNoEncontrado)
	}
	if err := prod.DescontarStock(cantidad); err != nil {
		return err
	}
	p.items = append(p.items, Item{
		nombre:         prod.Nombre(),
		precioUnitario: prod.Precio(),
		cantidad:       cantidad,
	})
	return nil
}

// Items devuelve una copia de las líneas del pedido.
func (p *Pedido) Items() []Item {
	copia := make([]Item, len(p.items))
	copy(copia, p.items)
	return copia
}

// Vacio indica si el pedido no tiene líneas.
func (p *Pedido) Vacio() bool { return len(p.items) == 0 }

// Estado devuelve el estado actual.
func (p *Pedido) Estado() Estado { return p.estado }

// Subtotal suma precio por cantidad de cada item.
func (p *Pedido) Subtotal() float64 {
	total := 0.0
	for _, it := range p.items {
		total += it.precioUnitario * float64(it.cantidad)
	}
	return total
}

// Total aplica la regla al subtotal. Un pedido vacío no tiene total.
func (p *Pedido) Total(r Regla) (float64, error) {
	if p.Vacio() {
		return 0, ErrPedidoVacio
	}
	if r == nil {
		return p.Subtotal(), nil
	}
	return r.Aplicar(p.Subtotal()), nil
}

// Avanzar pasa el pedido al siguiente estado: pendiente -> pagado -> enviado.
func (p *Pedido) Avanzar() error {
	switch p.estado {
	case Pendiente:
		p.estado = Pagado
	case Pagado:
		p.estado = Enviado
	default:
		return fmt.Errorf("%w (%s)", ErrEstadoFinal, p.estado)
	}
	return nil
}
