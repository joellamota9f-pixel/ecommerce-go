package catalogo

import (
	"errors"
	"testing"
)

func TestEliminar(t *testing.T) {
	cat := Nuevo()
	a, _ := NuevoProducto(1, "Laptop", 650, 5)
	b, _ := NuevoProducto(2, "Mouse", 15, 20)
	_ = cat.Agregar(a)
	_ = cat.Agregar(b)

	if err := cat.Eliminar(1); err != nil {
		t.Fatalf("no debería fallar: %v", err)
	}
	if _, err := cat.BuscarPorID(1); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("el producto eliminado no debe encontrarse, se obtuvo %v", err)
	}
	if len(cat.Listar()) != 1 {
		t.Errorf("debe quedar 1 producto, hay %d", len(cat.Listar()))
	}
	if err := cat.Eliminar(1); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("eliminar dos veces debe dar ErrNoEncontrado, se obtuvo %v", err)
	}
}
