package api

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ecommerce-go/catalogo"
	"ecommerce-go/pedidos"
)

// nuevoHandler crea un servidor con los mismos 3 productos de ejemplo del menú.
func nuevoHandler(t *testing.T) http.Handler {
	t.Helper()
	cat := catalogo.Nuevo()
	datos := []struct {
		id     int
		nombre string
		precio float64
		stock  int
	}{{1, "Laptop", 650, 5}, {2, "Mouse", 15.5, 20}, {3, "Teclado", 35, 2}}
	for _, d := range datos {
		p, err := catalogo.NuevoProducto(d.id, d.nombre, d.precio, d.stock)
		if err != nil {
			t.Fatal(err)
		}
		if err := cat.Agregar(p); err != nil {
			t.Fatal(err)
		}
	}
	return NuevoServidor(cat).Rutas()
}

func peticion(h http.Handler, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func casiIgual(a, b float64) bool { return math.Abs(a-b) < 0.0001 }

func TestListarYBuscarProductos(t *testing.T) {
	h := nuevoHandler(t)

	rec := peticion(h, "GET", "/api/productos", "")
	var todos []ProductoDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &todos); err != nil || rec.Code != http.StatusOK || len(todos) != 3 {
		t.Fatalf("se esperaban 3 productos con 200; código %d, error %v, lista %v", rec.Code, err, todos)
	}

	rec = peticion(h, "GET", "/api/productos?buscar=lap", "")
	var filtrados []ProductoDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &filtrados); err != nil || len(filtrados) != 1 || filtrados[0].Nombre != "Laptop" {
		t.Fatalf("la búsqueda 'lap' debe devolver solo la Laptop: %v (error %v)", filtrados, err)
	}
}

func TestCrearProductoValidaYDetectaDuplicados(t *testing.T) {
	h := nuevoHandler(t)

	if rec := peticion(h, "POST", "/api/productos", `{"id":10,"nombre":"Webcam","precio":35,"stock":12}`); rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201 y llegó %d: %s", rec.Code, rec.Body.String())
	}
	if rec := peticion(h, "POST", "/api/productos", `{"id":10,"nombre":"Otra","precio":5,"stock":1}`); rec.Code != http.StatusConflict {
		t.Errorf("un ID repetido debe dar 409, llegó %d", rec.Code)
	}
	if rec := peticion(h, "POST", "/api/productos", `{"id":11,"nombre":"Mala","precio":-5,"stock":1}`); rec.Code != http.StatusBadRequest {
		t.Errorf("un precio negativo debe dar 400, llegó %d", rec.Code)
	}
	if rec := peticion(h, "POST", "/api/productos", `esto no es json`); rec.Code != http.StatusBadRequest {
		t.Errorf("un JSON mal formado debe dar 400, llegó %d", rec.Code)
	}
}

func TestActualizarYEliminarProducto(t *testing.T) {
	h := nuevoHandler(t)

	rec := peticion(h, "PUT", "/api/productos/2", `{"nombre":"Mouse gamer","precio":25,"stock":8}`)
	var p ProductoDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || rec.Code != http.StatusOK || p.Nombre != "Mouse gamer" || p.Stock != 8 {
		t.Fatalf("actualización incorrecta: código %d, %+v, error %v", rec.Code, p, err)
	}
	if rec := peticion(h, "PUT", "/api/productos/2", `{"nombre":"","precio":25,"stock":8}`); rec.Code != http.StatusBadRequest {
		t.Errorf("un nombre vacío debe dar 400, llegó %d", rec.Code)
	}
	if rec := peticion(h, "DELETE", "/api/productos/2", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("se esperaba 204 y llegó %d", rec.Code)
	}
	if rec := peticion(h, "GET", "/api/productos/2", ""); rec.Code != http.StatusNotFound {
		t.Errorf("un producto eliminado debe dar 404, llegó %d", rec.Code)
	}
}

func TestFlujoCompletoDePedido(t *testing.T) {
	h := nuevoHandler(t)

	rec := peticion(h, "POST", "/api/pedidos", `{"cliente":"Ana Pérez","items":[{"producto_id":1,"cantidad":2}]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201 y llegó %d: %s", rec.Code, rec.Body.String())
	}
	var ped PedidoDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &ped); err != nil {
		t.Fatal(err)
	}
	// Subtotal 1300 > 100: descuento 10 % y luego IVA 15 % -> 1300 * 0.9 * 1.15 = 1345.5
	if !casiIgual(ped.Subtotal, 1300) || !casiIgual(ped.Total, 1345.5) || ped.Estado != pedidos.Pendiente {
		t.Errorf("pedido inesperado: %+v", ped)
	}

	// El stock de la Laptop bajó de 5 a 3.
	var prod ProductoDTO
	_ = json.Unmarshal(peticion(h, "GET", "/api/productos/1", "").Body.Bytes(), &prod)
	if prod.Stock != 3 {
		t.Errorf("el stock debería ser 3 y es %d", prod.Stock)
	}

	// pendiente -> pagado -> enviado -> error 409
	if rec := peticion(h, "POST", "/api/pedidos/1/avanzar", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"pagado"`) {
		t.Errorf("debe pasar a pagado: %d %s", rec.Code, rec.Body.String())
	}
	if rec := peticion(h, "POST", "/api/pedidos/1/avanzar", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"enviado"`) {
		t.Errorf("debe pasar a enviado: %d %s", rec.Code, rec.Body.String())
	}
	if rec := peticion(h, "POST", "/api/pedidos/1/avanzar", ""); rec.Code != http.StatusConflict {
		t.Errorf("un pedido enviado no puede avanzar (409), llegó %d", rec.Code)
	}
	if rec := peticion(h, "GET", "/api/pedidos/99", ""); rec.Code != http.StatusNotFound {
		t.Errorf("un pedido inexistente debe dar 404, llegó %d", rec.Code)
	}
}

func TestPedidoFallidoRestauraElStock(t *testing.T) {
	h := nuevoHandler(t)

	// La primera línea es válida (2 laptops), la segunda no (hay 2 teclados y se piden 5).
	rec := peticion(h, "POST", "/api/pedidos", `{"cliente":"Luis","items":[{"producto_id":1,"cantidad":2},{"producto_id":3,"cantidad":5}]}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("se esperaba 409 y llegó %d: %s", rec.Code, rec.Body.String())
	}
	var prod ProductoDTO
	_ = json.Unmarshal(peticion(h, "GET", "/api/productos/1", "").Body.Bytes(), &prod)
	if prod.Stock != 5 {
		t.Errorf("el stock de la laptop debía volver a 5 y es %d", prod.Stock)
	}
	if rec := peticion(h, "POST", "/api/pedidos", `{"cliente":"Luis","items":[]}`); rec.Code != http.StatusBadRequest {
		t.Errorf("un pedido sin productos debe dar 400, llegó %d", rec.Code)
	}
}

func TestReportes(t *testing.T) {
	h := nuevoHandler(t)

	var bajos []ProductoDTO
	_ = json.Unmarshal(peticion(h, "GET", "/api/reportes/stock-bajo", "").Body.Bytes(), &bajos)
	if len(bajos) != 1 || bajos[0].Nombre != "Teclado" {
		t.Errorf("solo el teclado tiene stock bajo: %v", bajos)
	}

	var inv map[string]float64
	_ = json.Unmarshal(peticion(h, "GET", "/api/reportes/valor-inventario", "").Body.Bytes(), &inv)
	if !casiIgual(inv["valor_inventario"], 3630) { // 650*5 + 15.5*20 + 35*2
		t.Errorf("el valor del inventario debería ser 3630 y es %v", inv)
	}

	peticion(h, "POST", "/api/pedidos", `{"cliente":"Ana","items":[{"producto_id":2,"cantidad":1}]}`)
	peticion(h, "POST", "/api/pedidos/1/avanzar", "")
	var res ResumenPedidos
	_ = json.Unmarshal(peticion(h, "GET", "/api/reportes/pedidos-por-estado", "").Body.Bytes(), &res)
	if res.Total != 1 || res.Pagados != 1 || res.Pendientes != 0 {
		t.Errorf("resumen inesperado: %+v", res)
	}
}
