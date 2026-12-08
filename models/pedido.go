package models

import (
	"errors"
	"fmt"
)

// DetallePedido representa un producto y su cantidad dentro de un pedido.
// Sus atributos son privados para proteger la información.
type DetallePedido struct {
	producto Producto
	cantidad int
}

// NuevoDetallePedido crea un detalle validando el producto y la cantidad.
func NuevoDetallePedido(producto Producto, cantidad int) (DetallePedido, error) {
	if producto.GetID() <= 0 {
		return DetallePedido{}, errors.New("el producto no es válido")
	}

	if cantidad <= 0 {
		return DetallePedido{}, errors.New("la cantidad debe ser mayor que cero")
	}

	if cantidad > producto.GetStock() {
		return DetallePedido{}, errors.New("stock insuficiente para el producto")
	}

	return DetallePedido{
		producto: producto,
		cantidad: cantidad,
	}, nil
}

// Getters para consultar los atributos privados del detalle.
func (d DetallePedido) GetProducto() Producto {
	return d.producto
}

func (d DetallePedido) GetCantidad() int {
	return d.cantidad
}

// Pedido representa una compra realizada por un cliente.
type Pedido struct {
	id       int
	cliente  Cliente
	detalles []DetallePedido
	total    float64
	estado   string
}

// NuevoPedido crea un pedido asociado a un cliente.
func NuevoPedido(id int, cliente Cliente) (Pedido, error) {
	if id <= 0 {
		return Pedido{}, errors.New("el ID del pedido debe ser mayor que cero")
	}

	if cliente.GetID() <= 0 {
		return Pedido{}, errors.New("el cliente no es válido")
	}

	return Pedido{
		id:       id,
		cliente:  cliente,
		detalles: []DetallePedido{},
		total:    0,
		estado:   "Pendiente",
	}, nil
}

// Getters para consultar la información del pedido.
func (p Pedido) GetID() int {
	return p.id
}

func (p Pedido) GetCliente() Cliente {
	return p.cliente
}

func (p Pedido) GetDetalles() []DetallePedido {
	return append([]DetallePedido(nil), p.detalles...)
}

func (p Pedido) GetTotal() float64 {
	return p.total
}

func (p Pedido) GetEstado() string {
	return p.estado
}

// AgregarDetalle incorpora un producto al pedido y actualiza el total.
func (p *Pedido) AgregarDetalle(detalle DetallePedido) error {
	if detalle.producto.GetID() <= 0 {
		return errors.New("el producto no es válido")
	}

	if detalle.cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor que cero")
	}

	p.detalles = append(p.detalles, detalle)
	return p.CalcularTotal()
}

// CalcularTotal calcula el valor de todos los productos del pedido.
func (p *Pedido) CalcularTotal() error {
	if len(p.detalles) == 0 {
		return errors.New("el pedido debe contener al menos un producto")
	}

	p.total = 0

	for _, detalle := range p.detalles {
		p.total += detalle.producto.GetPrecio() *
			float64(detalle.cantidad)
	}

	return nil
}

// SetEstado permite actualizar el estado del pedido.
func (p *Pedido) SetEstado(estado string) error {
	if estado == "" {
		return errors.New("el estado del pedido no puede estar vacío")
	}

	p.estado = estado
	return nil
}

// MostrarInfo presenta los datos del pedido y sus productos.
func (p Pedido) MostrarInfo() {
	fmt.Println("------- PEDIDO -------")
	fmt.Println("ID:", p.id)
	fmt.Println("Cliente:", p.cliente.GetNombre())

	fmt.Println("Productos:")

	for _, detalle := range p.detalles {
		fmt.Println(
			detalle.producto.GetNombre(),
			"Cantidad:", detalle.cantidad,
		)
	}

	fmt.Println("Total:", p.total)
	fmt.Println("Estado:", p.estado)
}
