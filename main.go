package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"ecommerce-go/catalogo"
	"ecommerce-go/pedidos"
	"ecommerce-go/reportes"
)

var errEntradaCerrada = errors.New("entrada cerrada")

type consola struct {
	lector *bufio.Scanner
}

func nuevaConsola() *consola {
	return &consola{lector: bufio.NewScanner(os.Stdin)}
}

// texto muestra el mensaje y devuelve la línea escrita, sin espacios sobrantes.
func (c *consola) texto(mensaje string) (string, error) {
	fmt.Print(mensaje)
	if !c.lector.Scan() {
		return "", errEntradaCerrada
	}
	return strings.TrimSpace(c.lector.Text()), nil
}

// entero lee un número entero; si el texto no lo es, devuelve un error claro.
func (c *consola) entero(mensaje string) (int, error) {
	s, err := c.texto(mensaje)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%q no es un número entero válido", s)
	}
	return n, nil
}

// decimal lee un número con decimales; acepta coma o punto
func (c *consola) decimal(mensaje string) (float64, error) {
	s, err := c.texto(mensaje)
	if err != nil {
		return 0, err
	}
	n, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
	if err != nil {
		return 0, fmt.Errorf("%q no es un número válido", s)
	}
	return n, nil
}

// listar muestra los productos en consola.
func listar(productos []*catalogo.Producto) {
	if len(productos) == 0 {
		fmt.Println("No hay productos para mostrar.")
		return
	}
	for _, p := range productos {
		fmt.Println(p)
	}
}

// agregarProducto pide los datos, crea el producto (el constructor los valida)
func agregarProducto(c *consola, cat *catalogo.Catalogo) error {
	id, err := c.entero("ID: ")
	if err != nil {
		return err
	}
	nombre, err := c.texto("Nombre: ")
	if err != nil {
		return err
	}
	precio, err := c.decimal("Precio: ")
	if err != nil {
		return err
	}
	stock, err := c.entero("Stock: ")
	if err != nil {
		return err
	}

	prod, err := catalogo.NuevoProducto(id, nombre, precio, stock)
	if err != nil {
		return err
	}
	if err := cat.Agregar(prod); err != nil {
		return err
	}
	fmt.Println("Producto agregado.")
	return nil
}

// crearPedido arma un pedido, calcula el total con reglas y avanza el estado.
func crearPedido(c *consola, cat *catalogo.Catalogo) error {
	pedido := pedidos.NuevoPedido()

	for {
		id, err := c.entero("ID del producto (0 para terminar): ")
		if err != nil {
			if errors.Is(err, errEntradaCerrada) {
				return err
			}
			fmt.Println("Error:", err)
			continue
		}
		if id == 0 {
			break
		}

		prod, err := cat.BuscarPorID(id)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		cantidad, err := c.entero("Cantidad: ")
		if err != nil {
			if errors.Is(err, errEntradaCerrada) {
				return err
			}
			fmt.Println("Error:", err)
			continue
		}

		// AgregarItem valida la cantidad y descuenta el stock en un solo paso.
		if err := pedido.AgregarItem(prod, cantidad); err != nil {
			fmt.Println("Error:", err)
			continue
		}
	}

	if pedido.Vacio() {
		return pedidos.ErrPedidoVacio
	}

	subtotal := pedido.Subtotal()
	regla, err := pedidos.ReglaPorDefecto(subtotal)
	if err != nil {
		return err
	}
	total, err := pedido.Total(regla)
	if err != nil {
		return err
	}

	fmt.Printf("Subtotal: $%.2f | Reglas: %s | Total: $%.2f\n", subtotal, regla.Descripcion(), total)
	fmt.Println("Estado:", pedido.Estado())
	if err := pedido.Avanzar(); err != nil {
		return err
	}
	fmt.Println("Estado actualizado a:", pedido.Estado())
	return nil
}

// cargarDatosDeEjemplo crea el catálogo inicial. Si algún dato fuera inválido
func cargarDatosDeEjemplo() (*catalogo.Catalogo, error) {
	cat := catalogo.Nuevo()
	datos := []struct {
		id     int
		nombre string
		precio float64
		stock  int
	}{
		{1, "Laptop", 650.00, 5},
		{2, "Mouse", 15.50, 20},
		{3, "Teclado", 35.00, 2},
	}
	for _, d := range datos {
		prod, err := catalogo.NuevoProducto(d.id, d.nombre, d.precio, d.stock)
		if err != nil {
			return nil, err
		}
		if err := cat.Agregar(prod); err != nil {
			return nil, err
		}
	}
	return cat, nil
}

func main() {
	web := flag.Bool("web", false, "inicia los servicios web en lugar del menú de consola")
	puerto := flag.String("puerto", "8080", "puerto de los servicios web")
	flag.Parse()

	cat, err := cargarDatosDeEjemplo()
	if err != nil {
		fmt.Println("No se pudo cargar el catálogo inicial:", err)
		os.Exit(1)
	}

	if *web {
		if err := servirWeb(cat, *puerto); err != nil {
			fmt.Println("Error en el servidor web:", err)
			os.Exit(1)
		}
		return
	}

	c := nuevaConsola()
	for {
		fmt.Println("\n===== TIENDA E-COMMERCE =====")
		fmt.Println("1. Agregar producto")
		fmt.Println("2. Listar catálogo")
		fmt.Println("3. Buscar producto")
		fmt.Println("4. Crear pedido")
		fmt.Println("5. Ver productos con stock bajo")
		fmt.Println("6. Ver valor del inventario")
		fmt.Println("0. Salir")

		opcion, err := c.entero("Opción: ")
		if err == nil {
			err = ejecutar(opcion, c, cat)
			if err == nil && opcion == 0 {
				return
			}
		}

		if err != nil {
			if errors.Is(err, errEntradaCerrada) {
				fmt.Println("\nEntrada cerrada. Hasta luego.")
				return
			}
			fmt.Println("Error:", err)
		}
	}
}

// ejecutar realiza la acción elegida en el menú y devuelve el error, si lo hay.
func ejecutar(opcion int, c *consola, cat *catalogo.Catalogo) error {
	switch opcion {
	case 1:
		return agregarProducto(c, cat)
	case 2:
		listar(cat.Listar())
	case 3:
		texto, err := c.texto("Buscar: ")
		if err != nil {
			return err
		}
		listar(cat.Buscar(texto))
	case 4:
		return crearPedido(c, cat)
	case 5:
		listar(reportes.ProductosBajoStock(cat, 3))
	case 6:
		fmt.Printf("Valor total del inventario: $%.2f\n", reportes.ValorInventario(cat))
	case 0:
		fmt.Println("¡Hasta luego!")
	default:
		return fmt.Errorf("la opción %d no es válida", opcion)
	}
	return nil
}
