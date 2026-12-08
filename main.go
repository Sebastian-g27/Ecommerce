package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"awesomeProject/models"
	"awesomeProject/services"
)

var lector = bufio.NewReader(os.Stdin)

// leerTexto captura información ingresada por el usuario.
func leerTexto(mensaje string) string {
	fmt.Print(mensaje)
	texto, _ := lector.ReadString('\n')
	return strings.TrimSpace(texto)
}

// leerEntero solicita un número entero y valida la entrada.
func leerEntero(mensaje string) int {
	for {
		texto := leerTexto(mensaje)
		valor, err := strconv.Atoi(texto)

		if err == nil {
			return valor
		}

		fmt.Println("Error: ingrese un número entero válido.")
	}
}

// leerDecimal permite ingresar precios con punto o coma decimal.
func leerDecimal(mensaje string) float64 {
	for {
		texto := strings.ReplaceAll(leerTexto(mensaje), ",", ".")
		valor, err := strconv.ParseFloat(texto, 64)

		if err == nil {
			return valor
		}

		fmt.Println("Error: ingrese un precio válido.")
	}
}

// gestionarProductos administra las operaciones de productos.
func gestionarProductos(s services.ProductoServiceInterface) {
	for {
		fmt.Println("\n===== GESTION DE PRODUCTOS =====")
		fmt.Println("1. Registrar producto")
		fmt.Println("2. Listar productos")
		fmt.Println("3. Buscar producto")
		fmt.Println("4. Eliminar producto")
		fmt.Println("5. Volver al menu")

		opcion := leerTexto("Seleccione: ")

		switch opcion {
		case "1":
			id := leerEntero("Ingrese el ID: ")
			nombre := leerTexto("Ingrese el nombre: ")
			precio := leerDecimal("Ingrese el precio: ")
			stock := leerEntero("Ingrese el stock: ")
			categoria := leerTexto("Ingrese la categoria: ")

			producto, err := models.NewProducto(
				id, nombre, precio, stock, categoria,
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			err = s.RegistrarProducto(producto)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Producto registrado correctamente.")
			}

		case "2":
			mostrarTablaProductos(s.ListarProductos())

		case "3":
			id := leerEntero("Ingrese el ID del producto: ")
			producto, err := s.BuscarProducto(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				producto.MostrarInfo()
			}

		case "4":
			id := leerEntero("Ingrese el ID a eliminar: ")
			err := s.EliminarProducto(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Producto eliminado correctamente.")
			}

		case "5":
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// gestionarClientes administra el registro de clientes.
func gestionarClientes(s services.ClienteServiceInterface) {
	for {
		fmt.Println("\n===== GESTION DE CLIENTES =====")
		fmt.Println("1. Registrar cliente")
		fmt.Println("2. Listar clientes")
		fmt.Println("3. Buscar cliente")
		fmt.Println("4. Eliminar cliente")
		fmt.Println("5. Volver al menu")

		opcion := leerTexto("Seleccione: ")

		switch opcion {
		case "1":
			id := leerEntero("Ingrese el ID: ")
			nombre := leerTexto("Ingrese el nombre: ")
			correo := leerTexto("Ingrese el correo: ")
			telefono := leerTexto("Ingrese el telefono: ")
			direccion := leerTexto("Ingrese la direccion: ")

			cliente := models.NuevoCliente(
				id, nombre, correo, telefono, direccion,
			)

			err := s.RegistrarCliente(cliente)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Cliente registrado correctamente.")
			}

		case "2":
			fmt.Println("\n===== LISTA DE CLIENTES =====")

			clientes := s.ListarClientes()

			if len(clientes) == 0 {
				fmt.Println("No hay clientes registrados.")
				continue
			}

			for _, cliente := range clientes {
				cliente.MostrarInfo()
			}

		case "3":
			id := leerEntero("Ingrese el ID del cliente: ")
			cliente, err := s.BuscarCliente(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				cliente.MostrarInfo()
			}

		case "4":
			id := leerEntero("Ingrese el ID a eliminar: ")
			err := s.EliminarCliente(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Cliente eliminado correctamente.")
			}

		case "5":
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// gestionarPedidos permite crear, consultar y eliminar pedidos.
func gestionarPedidos(
	ps services.PedidoServiceInterface,
	cs services.ClienteServiceInterface,
	prods services.ProductoServiceInterface,
) {
	for {
		fmt.Println("\n===== GESTION DE PEDIDOS =====")
		fmt.Println("1. Registrar pedido")
		fmt.Println("2. Listar pedidos")
		fmt.Println("3. Buscar pedido")
		fmt.Println("4. Eliminar pedido")
		fmt.Println("5. Volver al menu")

		opcion := leerTexto("Seleccione: ")

		switch opcion {
		case "1":
			id := leerEntero("Ingrese el ID del pedido: ")
			idCliente := leerEntero("Ingrese el ID del cliente: ")

			cliente, err := cs.BuscarCliente(idCliente)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			pedido, err := models.NuevoPedido(id, cliente)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			// Permite agregar varios productos al mismo pedido.
			for {
				idProducto := leerEntero(
					"Ingrese el ID del producto: ",
				)

				producto, err := prods.BuscarProducto(idProducto)

				if err != nil {
					fmt.Println("Error:", err)
					continue
				}

				cantidad := leerEntero("Ingrese la cantidad: ")

				detalle, err := models.NuevoDetallePedido(
					producto, cantidad,
				)

				if err != nil {
					fmt.Println("Error:", err)
					continue
				}

				err = pedido.AgregarDetalle(detalle)

				if err != nil {
					fmt.Println("Error:", err)
					continue
				}

				fmt.Println("Producto agregado al pedido.")

				continuar := leerTexto(
					"¿Desea agregar otro producto? (s/n): ",
				)

				if strings.ToLower(continuar) != "s" {
					break
				}
			}

			err = ps.RegistrarPedido(pedido)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Pedido registrado correctamente.")
				pedido.MostrarInfo()
			}

		case "2":
			fmt.Println("\n===== LISTA DE PEDIDOS =====")

			pedidos := ps.ListarPedidos()

			if len(pedidos) == 0 {
				fmt.Println("No hay pedidos registrados.")
				continue
			}

			for _, pedido := range pedidos {
				pedido.MostrarInfo()
			}

		case "3":
			id := leerEntero("Ingrese el ID del pedido: ")
			pedido, err := ps.BuscarPedido(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				pedido.MostrarInfo()
			}

		case "4":
			id := leerEntero("Ingrese el ID a eliminar: ")
			err := ps.EliminarPedido(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Pedido eliminado correctamente.")
			}

		case "5":
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// mostrarTablaProductos presenta los productos en formato de tabla.
func mostrarTablaProductos(productos []models.Producto) {
	fmt.Println("\n================ LISTA DE PRODUCTOS ================")

	fmt.Printf("| %-5s | %-20s | %-10s | %-8s | %-15s |\n",
		"ID", "NOMBRE", "PRECIO", "STOCK", "CATEGORIA")

	fmt.Println(strings.Repeat("-", 75))

	if len(productos) == 0 {
		fmt.Println("No hay productos registrados.")
		return
	}

	for _, p := range productos {
		fmt.Printf("| %-5d | %-20s | %-10.2f | %-8d | %-15s |\n",
			p.GetID(),
			p.GetNombre(),
			p.GetPrecio(),
			p.GetStock(),
			p.GetCategoria(),
		)
	}

	fmt.Println(strings.Repeat("-", 75))
}

// main inicializa los servicios y controla el menu principal.
func main() {

	// Se crean los servicios utilizando sus constructores.
	// Las variables utilizan interfaces para desacoplar el programa.
	var productoService services.ProductoServiceInterface = services.NuevoProductoService()

	var clienteService services.ClienteServiceInterface = services.NuevoClienteService()

	var pedidoService services.PedidoServiceInterface = services.NuevoPedidoService()

	for {
		fmt.Println("\n================================")
		fmt.Println("    SISTEMA DE GESTION E-COMMERCE")
		fmt.Println("================================")
		fmt.Println("1. Gestion de productos")
		fmt.Println("2. Gestion de clientes")
		fmt.Println("3. Gestion de pedidos")
		fmt.Println("4. Mostrar reportes")
		fmt.Println("5. Salir")
		fmt.Println("================================")

		opcion := leerTexto("Seleccione una opcion: ")

		switch opcion {
		case "1":
			gestionarProductos(productoService)

		case "2":
			gestionarClientes(clienteService)

		case "3":
			gestionarPedidos(
				pedidoService,
				clienteService,
				productoService,
			)

		case "4":
			fmt.Println("\n========== REPORTES ==========")
			fmt.Println("Total de productos:",
				len(productoService.ListarProductos()))
			fmt.Println("Total de clientes:",
				len(clienteService.ListarClientes()))
			fmt.Println("Total de pedidos:",
				len(pedidoService.ListarPedidos()))
			fmt.Println("==============================")

		case "5":
			fmt.Println("Gracias por utilizar el sistema E-Commerce.")
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}
