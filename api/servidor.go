// Paquete api expone el sistema como SERVICIOS WEB con serialización JSON
// (Unidad 4). Reutiliza los paquetes catalogo, pedidos y reportes sin
// modificar su lógica: solo traduce peticiones HTTP a llamadas a esos paquetes.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"ecommerce-go/catalogo"
	"ecommerce-go/pedidos"
	"ecommerce-go/reportes"
)

// Errores propios del paquete.
var (
	ErrPeticionInvalida = errors.New("petición inválida")
	ErrPedidoNoExiste   = errors.New("pedido no encontrado")
)

// registro asocia un Pedido con los datos que el paquete pedidos no guarda
// (número, cliente y fecha).
type registro struct {
	id      int
	cliente string
	fecha   time.Time
	pedido  *pedidos.Pedido
}

// Servidor agrupa el catálogo y los pedidos. El catálogo no es seguro para
// uso concurrente, por eso un único mutex protege todas las operaciones.
type Servidor struct {
	mu        sync.Mutex
	cat       *catalogo.Catalogo
	registros map[int]*registro
	siguiente int
}

// NuevoServidor crea el servidor sobre un catálogo existente.
func NuevoServidor(cat *catalogo.Catalogo) *Servidor {
	return &Servidor{cat: cat, registros: make(map[int]*registro), siguiente: 1}
}

// Rutas registra los 13 servicios web (Go 1.22+: "MÉTODO /ruta/{parámetro}").
func (s *Servidor) Rutas() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/salud", s.salud) // 1

	mux.HandleFunc("GET /api/productos", s.listarProductos)         // 2
	mux.HandleFunc("GET /api/productos/{id}", s.obtenerProducto)    // 3
	mux.HandleFunc("POST /api/productos", s.crearProducto)          // 4
	mux.HandleFunc("PUT /api/productos/{id}", s.actualizarProducto) // 5
	mux.HandleFunc("DELETE /api/productos/{id}", s.eliminarProducto) // 6

	mux.HandleFunc("POST /api/pedidos", s.crearPedido)                  // 7
	mux.HandleFunc("GET /api/pedidos", s.listarPedidos)                 // 8
	mux.HandleFunc("GET /api/pedidos/{id}", s.obtenerPedido)            // 9
	mux.HandleFunc("POST /api/pedidos/{id}/avanzar", s.avanzarPedido)   // 10

	mux.HandleFunc("GET /api/reportes/stock-bajo", s.reporteStockBajo)              // 11
	mux.HandleFunc("GET /api/reportes/valor-inventario", s.reporteValorInventario)  // 12
	mux.HandleFunc("GET /api/reportes/pedidos-por-estado", s.reportePedidosPorEstado) // 13

	return registrar(mux)
}

// ---------- DTOs: forma JSON de los datos (los campos reales son privados) ----------

type ProductoDTO struct {
	ID     int     `json:"id"`
	Nombre string  `json:"nombre"`
	Precio float64 `json:"precio"`
	Stock  int     `json:"stock"`
}

type ItemDTO struct {
	Nombre         string  `json:"nombre"`
	PrecioUnitario float64 `json:"precio_unitario"`
	Cantidad       int     `json:"cantidad"`
}

type PedidoDTO struct {
	ID       int            `json:"id"`
	Cliente  string         `json:"cliente"`
	Fecha    time.Time      `json:"fecha"`
	Estado   pedidos.Estado `json:"estado"`
	Items    []ItemDTO      `json:"items"`
	Subtotal float64        `json:"subtotal"`
	Reglas   string         `json:"reglas"`
	Total    float64        `json:"total"`
}

func redondear(v float64) float64 { return math.Round(v*100) / 100 }

func aProductoDTO(p *catalogo.Producto) ProductoDTO {
	return ProductoDTO{ID: p.ID(), Nombre: p.Nombre(), Precio: p.Precio(), Stock: p.Stock()}
}

func aProductosDTO(lista []*catalogo.Producto) []ProductoDTO {
	salida := make([]ProductoDTO, 0, len(lista))
	for _, p := range lista {
		salida = append(salida, aProductoDTO(p))
	}
	return salida
}

// aPedidoDTO calcula subtotal, reglas y total con las funciones del paquete pedidos.
func aPedidoDTO(r *registro) (PedidoDTO, error) {
	subtotal := r.pedido.Subtotal()
	regla, err := pedidos.ReglaPorDefecto(subtotal)
	if err != nil {
		return PedidoDTO{}, err
	}
	total, err := r.pedido.Total(regla)
	if err != nil {
		return PedidoDTO{}, err
	}
	items := make([]ItemDTO, 0)
	for _, it := range r.pedido.Items() {
		items = append(items, ItemDTO{Nombre: it.Nombre(), PrecioUnitario: it.PrecioUnitario(), Cantidad: it.Cantidad()})
	}
	return PedidoDTO{
		ID: r.id, Cliente: r.cliente, Fecha: r.fecha, Estado: r.pedido.Estado(),
		Items: items, Subtotal: redondear(subtotal), Reglas: regla.Descripcion(), Total: redondear(total),
	}, nil
}

// ---------- Utilidades comunes ----------

// registrar es un middleware que anota cada petición en el log.
func registrar(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		siguiente.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(inicio))
	})
}

func responderJSON(w http.ResponseWriter, estado int, datos any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	if err := json.NewEncoder(w).Encode(datos); err != nil {
		log.Printf("error al serializar la respuesta: %v", err)
	}
}

// responderError traduce los errores del sistema a códigos HTTP usando errors.Is.
func responderError(w http.ResponseWriter, err error) {
	estado := http.StatusInternalServerError
	switch {
	case errors.Is(err, catalogo.ErrNoEncontrado), errors.Is(err, ErrPedidoNoExiste):
		estado = http.StatusNotFound
	case errors.Is(err, catalogo.ErrDatoInvalido), errors.Is(err, ErrPeticionInvalida), errors.Is(err, pedidos.ErrPedidoVacio):
		estado = http.StatusBadRequest
	case errors.Is(err, catalogo.ErrIDDuplicado), errors.Is(err, catalogo.ErrStockInsuficiente),
		errors.Is(err, pedidos.ErrEstadoFinal), errors.Is(err, pedidos.ErrPedidoNoPendiente):
		estado = http.StatusConflict
	}
	responderJSON(w, estado, map[string]string{"error": err.Error()})
}

func leerJSON(w http.ResponseWriter, r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // máximo 1 MB
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return fmt.Errorf("%w: JSON mal formado (%v)", ErrPeticionInvalida, err)
	}
	return nil
}

func idDePath(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: el id debe ser un entero positivo", ErrPeticionInvalida)
	}
	return id, nil
}

func enteroDeQuery(r *http.Request, nombre string, porDefecto int) (int, error) {
	texto := r.URL.Query().Get(nombre)
	if texto == "" {
		return porDefecto, nil
	}
	n, err := strconv.Atoi(texto)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%w: %q debe ser un entero positivo", ErrPeticionInvalida, nombre)
	}
	return n, nil
}

// ---------- 1. Salud ----------

func (s *Servidor) salud(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, map[string]string{"estado": "ok", "servicio": "ecommerce-go"})
}

// ---------- 2-6. Productos ----------

type cuerpoNuevoProducto struct {
	ID     int     `json:"id"`
	Nombre string  `json:"nombre"`
	Precio float64 `json:"precio"`
	Stock  int     `json:"stock"`
}

type cuerpoProducto struct {
	Nombre string  `json:"nombre"`
	Precio float64 `json:"precio"`
	Stock  int     `json:"stock"`
}

func (s *Servidor) listarProductos(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if texto := strings.TrimSpace(r.URL.Query().Get("buscar")); texto != "" {
		responderJSON(w, http.StatusOK, aProductosDTO(s.cat.Buscar(texto)))
		return
	}
	responderJSON(w, http.StatusOK, aProductosDTO(s.cat.Listar()))
}

func (s *Servidor) obtenerProducto(w http.ResponseWriter, r *http.Request) {
	id, err := idDePath(r)
	if err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	p, err := s.cat.BuscarPorID(id)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, aProductoDTO(p))
}

func (s *Servidor) crearProducto(w http.ResponseWriter, r *http.Request) {
	var c cuerpoNuevoProducto
	if err := leerJSON(w, r, &c); err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	p, err := catalogo.NuevoProducto(c.ID, c.Nombre, c.Precio, c.Stock) // valida los datos
	if err != nil {
		responderError(w, err)
		return
	}
	if err := s.cat.Agregar(p); err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusCreated, aProductoDTO(p))
}

func (s *Servidor) actualizarProducto(w http.ResponseWriter, r *http.Request) {
	id, err := idDePath(r)
	if err != nil {
		responderError(w, err)
		return
	}
	var c cuerpoProducto
	if err := leerJSON(w, r, &c); err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	p, err := s.cat.BuscarPorID(id)
	if err != nil {
		responderError(w, err)
		return
	}
	// Primero se validan TODOS los datos; así no se actualiza a medias.
	if _, err := catalogo.NuevoProducto(id, c.Nombre, c.Precio, c.Stock); err != nil {
		responderError(w, err)
		return
	}
	if err := p.SetNombre(c.Nombre); err != nil {
		responderError(w, err)
		return
	}
	if err := p.SetPrecio(c.Precio); err != nil {
		responderError(w, err)
		return
	}
	if err := p.SetStock(c.Stock); err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, aProductoDTO(p))
}

func (s *Servidor) eliminarProducto(w http.ResponseWriter, r *http.Request) {
	id, err := idDePath(r)
	if err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.cat.Eliminar(id); err != nil {
		responderError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------- 7-10. Pedidos ----------

type cuerpoLinea struct {
	ProductoID int `json:"producto_id"`
	Cantidad   int `json:"cantidad"`
}

type cuerpoPedido struct {
	Cliente string        `json:"cliente"`
	Items   []cuerpoLinea `json:"items"`
}

func (s *Servidor) crearPedido(w http.ResponseWriter, r *http.Request) {
	var c cuerpoPedido
	if err := leerJSON(w, r, &c); err != nil {
		responderError(w, err)
		return
	}
	cliente := strings.TrimSpace(c.Cliente)
	if cliente == "" {
		responderError(w, fmt.Errorf("%w: el cliente es obligatorio", ErrPeticionInvalida))
		return
	}
	if len(c.Items) == 0 {
		responderError(w, pedidos.ErrPedidoVacio)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// AgregarItem descuenta el stock línea por línea. Si una línea falla, se
	// restauran los stocks originales para no dejar el inventario a medias.
	originales := make(map[int]int)
	revertir := func() {
		for id, stock := range originales {
			if p, err := s.cat.BuscarPorID(id); err == nil {
				_ = p.SetStock(stock)
			}
		}
	}

	ped := pedidos.NuevoPedido()
	for _, linea := range c.Items {
		prod, err := s.cat.BuscarPorID(linea.ProductoID)
		if err != nil {
			revertir()
			responderError(w, err)
			return
		}
		if _, visto := originales[prod.ID()]; !visto {
			originales[prod.ID()] = prod.Stock()
		}
		if err := ped.AgregarItem(prod, linea.Cantidad); err != nil {
			revertir()
			responderError(w, err)
			return
		}
	}

	reg := &registro{id: s.siguiente, cliente: cliente, fecha: time.Now(), pedido: ped}
	dto, err := aPedidoDTO(reg)
	if err != nil {
		revertir()
		responderError(w, err)
		return
	}
	s.registros[reg.id] = reg
	s.siguiente++
	responderJSON(w, http.StatusCreated, dto)
}

// ordenados devuelve los registros por número de pedido (debe llamarse con el mutex tomado).
func (s *Servidor) ordenados() []*registro {
	lista := make([]*registro, 0, len(s.registros))
	for _, reg := range s.registros {
		lista = append(lista, reg)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].id < lista[j].id })
	return lista
}

func (s *Servidor) listarPedidos(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	salida := make([]PedidoDTO, 0)
	for _, reg := range s.ordenados() {
		dto, err := aPedidoDTO(reg)
		if err != nil {
			responderError(w, err)
			return
		}
		salida = append(salida, dto)
	}
	responderJSON(w, http.StatusOK, salida)
}

func (s *Servidor) obtenerPedido(w http.ResponseWriter, r *http.Request) {
	id, err := idDePath(r)
	if err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	reg, ok := s.registros[id]
	if !ok {
		responderError(w, fmt.Errorf("%w (ID %d)", ErrPedidoNoExiste, id))
		return
	}
	dto, err := aPedidoDTO(reg)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, dto)
}

// avanzarPedido pasa el pedido a su siguiente estado: pendiente -> pagado -> enviado.
func (s *Servidor) avanzarPedido(w http.ResponseWriter, r *http.Request) {
	id, err := idDePath(r)
	if err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	reg, ok := s.registros[id]
	if !ok {
		responderError(w, fmt.Errorf("%w (ID %d)", ErrPedidoNoExiste, id))
		return
	}
	if err := reg.pedido.Avanzar(); err != nil {
		responderError(w, err)
		return
	}
	dto, err := aPedidoDTO(reg)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, dto)
}

// ---------- 11-13. Reportes ----------

func (s *Servidor) reporteStockBajo(w http.ResponseWriter, r *http.Request) {
	limite, err := enteroDeQuery(r, "limite", 3)
	if err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	// s.cat cumple la interfaz reportes.Listador.
	responderJSON(w, http.StatusOK, aProductosDTO(reportes.ProductosBajoStock(s.cat, limite)))
}

func (s *Servidor) reporteValorInventario(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	responderJSON(w, http.StatusOK, map[string]float64{"valor_inventario": redondear(reportes.ValorInventario(s.cat))})
}

// ResumenPedidos cuenta los pedidos por estado.
type ResumenPedidos struct {
	Total      int     `json:"total_pedidos"`
	Pendientes int     `json:"pendientes"`
	Pagados    int     `json:"pagados"`
	Enviados   int     `json:"enviados"`
	Ingresos   float64 `json:"ingresos_cobrados"` // suma de pedidos pagados y enviados
}

func (s *Servidor) reportePedidosPorEstado(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	resumen := ResumenPedidos{Total: len(s.registros)}
	for _, reg := range s.registros {
		switch reg.pedido.Estado() {
		case pedidos.Pendiente:
			resumen.Pendientes++
			continue
		case pedidos.Pagado:
			resumen.Pagados++
		case pedidos.Enviado:
			resumen.Enviados++
		}
		dto, err := aPedidoDTO(reg)
		if err != nil {
			responderError(w, err)
			return
		}
		resumen.Ingresos += dto.Total
	}
	resumen.Ingresos = redondear(resumen.Ingresos)
	responderJSON(w, http.StatusOK, resumen)
}
