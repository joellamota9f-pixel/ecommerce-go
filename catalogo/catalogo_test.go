package catalogo

import (
	"errors"
	"testing"
)

func TestNuevoProductoValida(t *testing.T) {
	if _, err := NuevoProducto(0, "Laptop", 650, 5); !errors.Is(err, ErrDatoInvalido) {
		t.Errorf("un ID de 0 debe dar ErrDatoInvalido, se obtuvo %v", err)
	}
	if _, err := NuevoProducto(1, "  ", 650, 5); !errors.Is(err, ErrDatoInvalido) {
		t.Errorf("un nombre vacío debe dar ErrDatoInvalido, se obtuvo %v", err)
	}
	if _, err := NuevoProducto(1, "Laptop", -5, 5); !errors.Is(err, ErrDatoInvalido) {
		t.Errorf("un precio negativo debe dar ErrDatoInvalido, se obtuvo %v", err)
	}
	p, err := NuevoProducto(1, "Laptop", 650, 5)
	if err != nil || p.Nombre() != "Laptop" {
		t.Errorf("un producto válido debe crearse sin error, se obtuvo %v", err)
	}
}

func TestDescontarStock(t *testing.T) {
	p, _ := NuevoProducto(1, "Laptop", 650, 5)

	if err := p.DescontarStock(2); err != nil || p.Stock() != 3 {
		t.Errorf("el stock debería ser 3, es %d (error: %v)", p.Stock(), err)
	}
	if err := p.DescontarStock(10); !errors.Is(err, ErrStockInsuficiente) {
		t.Errorf("debe dar ErrStockInsuficiente, se obtuvo %v", err)
	}
	if p.Stock() != 3 {
		t.Errorf("un descuento fallido no debe cambiar el stock, es %d", p.Stock())
	}
}

func TestAgregarYBuscar(t *testing.T) {
	cat := Nuevo()
	p, _ := NuevoProducto(1, "Laptop", 650, 5)

	if err := cat.Agregar(p); err != nil {
		t.Fatalf("no debería fallar: %v", err)
	}
	if err := cat.Agregar(p); !errors.Is(err, ErrIDDuplicado) {
		t.Errorf("debe dar ErrIDDuplicado, se obtuvo %v", err)
	}
	if _, err := cat.BuscarPorID(99); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("debe dar ErrNoEncontrado, se obtuvo %v", err)
	}
	if len(cat.Buscar("lap")) != 1 {
		t.Error("Buscar debe encontrar 'Laptop' con el texto 'lap'")
	}
}

func TestListarDevuelveCopia(t *testing.T) {
	cat := Nuevo()
	p, _ := NuevoProducto(1, "Laptop", 650, 5)
	_ = cat.Agregar(p)

	lista := cat.Listar()
	lista[0] = nil // modificar la copia no debe afectar al catálogo

	if _, err := cat.BuscarPorID(1); err != nil {
		t.Errorf("el catálogo interno cambió: %v", err)
	}
}

func TestSettersValidanDatos(t *testing.T) {
	p, err := NuevoProducto(2, "Mouse", 15, 4)
	if err != nil {
		t.Fatal(err)
	}

	if err := p.SetNombre("  Teclado  "); err != nil || p.Nombre() != "Teclado" {
		t.Errorf("SetNombre no actualizó correctamente: nombre=%q error=%v", p.Nombre(), err)
	}
	if err := p.SetPrecio(25.50); err != nil || p.Precio() != 25.50 {
		t.Errorf("SetPrecio no actualizó correctamente: precio=%.2f error=%v", p.Precio(), err)
	}
	if err := p.SetStock(10); err != nil || p.Stock() != 10 {
		t.Errorf("SetStock no actualizó correctamente: stock=%d error=%v", p.Stock(), err)
	}

	if err := p.SetNombre("   "); !errors.Is(err, ErrDatoInvalido) {
		t.Errorf("un nombre vacío debe rechazarse, se obtuvo %v", err)
	}
	if err := p.SetPrecio(0); !errors.Is(err, ErrDatoInvalido) {
		t.Errorf("un precio cero debe rechazarse, se obtuvo %v", err)
	}
	if err := p.SetStock(-1); !errors.Is(err, ErrDatoInvalido) {
		t.Errorf("un stock negativo debe rechazarse, se obtuvo %v", err)
	}
	if p.Nombre() != "Teclado" || p.Precio() != 25.50 || p.Stock() != 10 {
		t.Error("un setter inválido no debe modificar el producto")
	}
}
