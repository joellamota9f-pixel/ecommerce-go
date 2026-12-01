package pedidos

import (
	"errors"
	"math"
	"testing"

	"ecommerce-go/catalogo"
)

func casiIgual(a, b float64) bool {
	return math.Abs(a-b) < 0.0001
}

func TestComponer(t *testing.T) {
	desc, _ := NuevoDescuento(10)
	imp, _ := NuevoIVA(15)
	regla := Componer(desc, imp)

	esperado := 103.5 // 100 - 10% = 90; 90 + 15% = 103.5
	if resultado := regla.Aplicar(100); !casiIgual(resultado, esperado) {
		t.Errorf("esperado %.2f, obtenido %.2f", esperado, resultado)
	}
}

func TestPorcentajeInvalido(t *testing.T) {
	if _, err := NuevoDescuento(150); !errors.Is(err, ErrPorcentajeInvalido) {
		t.Errorf("debe dar ErrPorcentajeInvalido, se obtuvo %v", err)
	}
	if _, err := NuevoIVA(-1); !errors.Is(err, ErrPorcentajeInvalido) {
		t.Errorf("debe dar ErrPorcentajeInvalido, se obtuvo %v", err)
	}
}

func TestAgregarItemDescuentaStock(t *testing.T) {
	prod, _ := catalogo.NuevoProducto(1, "Laptop", 650, 5)
	ped := NuevoPedido()

	if err := ped.AgregarItem(prod, 2); err != nil {
		t.Fatalf("no debería fallar: %v", err)
	}
	if prod.Stock() != 3 {
		t.Errorf("el stock debería ser 3, es %d", prod.Stock())
	}
	if !casiIgual(ped.Subtotal(), 1300) {
		t.Errorf("el subtotal debería ser 1300, es %.2f", ped.Subtotal())
	}
}

func TestAgregarItemSinStock(t *testing.T) {
	prod, _ := catalogo.NuevoProducto(1, "Laptop", 650, 1)
	ped := NuevoPedido()

	if err := ped.AgregarItem(prod, 5); !errors.Is(err, catalogo.ErrStockInsuficiente) {
		t.Errorf("debe dar ErrStockInsuficiente, se obtuvo %v", err)
	}
	if !ped.Vacio() {
		t.Error("un item rechazado no debe quedar en el pedido")
	}
}

func TestTotalPedidoVacio(t *testing.T) {
	if _, err := NuevoPedido().Total(nil); !errors.Is(err, ErrPedidoVacio) {
		t.Errorf("debe dar ErrPedidoVacio, se obtuvo %v", err)
	}
}

func TestAvanzar(t *testing.T) {
	ped := NuevoPedido()
	if ped.Estado() != Pendiente {
		t.Fatal("un pedido nuevo debe estar pendiente")
	}
	_ = ped.Avanzar()
	if ped.Estado() != Pagado {
		t.Error("pendiente debe pasar a pagado")
	}
	_ = ped.Avanzar()
	if ped.Estado() != Enviado {
		t.Error("pagado debe pasar a enviado")
	}
	if err := ped.Avanzar(); !errors.Is(err, ErrEstadoFinal) {
		t.Errorf("enviado no debe avanzar; se obtuvo %v", err)
	}
}

func TestNoAgregarItemsCuandoPedidoYaNoEstaPendiente(t *testing.T) {
	prod, err := catalogo.NuevoProducto(8, "Monitor", 180, 3)
	if err != nil {
		t.Fatal(err)
	}
	ped := NuevoPedido()
	if err := ped.Avanzar(); err != nil {
		t.Fatal(err)
	}

	if err := ped.AgregarItem(prod, 1); !errors.Is(err, ErrPedidoNoPendiente) {
		t.Errorf("no debe permitir agregar productos a un pedido pagado; se obtuvo %v", err)
	}
	if prod.Stock() != 3 || len(ped.Items()) != 0 {
		t.Error("el stock y el pedido deben permanecer sin cambios")
	}
}
