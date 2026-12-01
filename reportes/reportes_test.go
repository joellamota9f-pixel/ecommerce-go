package reportes

import (
	"math"
	"testing"

	"ecommerce-go/catalogo"
)

// catalogoFalso demuestra la interfaz: reportes funciona con cualquier tipo
// que tenga el método Listar().
type catalogoFalso struct{ productos []*catalogo.Producto }

func (c catalogoFalso) Listar() []*catalogo.Producto { return c.productos }

func TestReportes(t *testing.T) {
	a, _ := catalogo.NuevoProducto(1, "Laptop", 650, 5)
	b, _ := catalogo.NuevoProducto(2, "Teclado", 35, 2)
	falso := catalogoFalso{productos: []*catalogo.Producto{a, b}}

	if bajos := ProductosBajoStock(falso, 3); len(bajos) != 1 || bajos[0].ID() != 2 {
		t.Errorf("solo el teclado tiene stock bajo, se obtuvo %v", bajos)
	}
	if v := ValorInventario(falso); math.Abs(v-3320) > 0.0001 { // 650*5 + 35*2
		t.Errorf("el valor debería ser 3320, es %.2f", v)
	}
}
