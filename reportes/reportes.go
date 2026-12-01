package reportes

import "ecommerce-go/catalogo"

// Listador es una INTERFACE definida por quien la usa: reportes solo necesita
// poder listar productos. Cualquier tipo con un método Listar() sirve (el
// *catalogo.Catalogo, o uno falso en las pruebas), sin acoplarse a una
// implementación concreta.
type Listador interface {
	Listar() []*catalogo.Producto
}

// ProductosBajoStock devuelve los productos con stock igual o menor al límite.
func ProductosBajoStock(origen Listador, limite int) []*catalogo.Producto {
	resultado := []*catalogo.Producto{}
	for _, p := range origen.Listar() {
		if p.Stock() <= limite {
			resultado = append(resultado, p)
		}
	}
	return resultado
}

// ValorInventario calcula el valor total del inventario (precio x stock).
func ValorInventario(origen Listador) float64 {
	total := 0.0
	for _, p := range origen.Listar() {
		total += p.Precio() * float64(p.Stock())
	}
	return total
}
