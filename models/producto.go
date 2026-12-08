package models

import (
	"errors"
	"fmt"
	"strings"
)

// Producto representa un artículo del sistema E-Commerce.
// Sus atributos privados solo pueden modificarse mediante métodos controlados.
type Producto struct {
	id        int
	nombre    string
	precio    float64
	stock     int
	categoria string
}

// NewProducto crea un producto y valida que sus datos sean correctos.
func NewProducto(id int, nombre string, precio float64, stock int, categoria string) (Producto, error) {

	// Validación de los datos antes de crear el producto.
	if id <= 0 {
		return Producto{}, errors.New("el ID debe ser mayor que cero")
	}

	if strings.TrimSpace(nombre) == "" {
		return Producto{}, errors.New("el nombre es obligatorio")
	}

	if precio <= 0 {
		return Producto{}, errors.New("el precio debe ser mayor que cero")
	}

	if stock < 0 {
		return Producto{}, errors.New("el stock no puede ser negativo")
	}

	if strings.TrimSpace(categoria) == "" {
		return Producto{}, errors.New("la categoría es obligatoria")
	}

	return Producto{
		id:        id,
		nombre:    strings.TrimSpace(nombre),
		precio:    precio,
		stock:     stock,
		categoria: strings.TrimSpace(categoria),
	}, nil
}

// Getters: permiten consultar los atributos privados del producto.
func (p Producto) GetID() int {
	return p.id
}

func (p Producto) GetNombre() string {
	return p.nombre
}

func (p Producto) GetPrecio() float64 {
	return p.precio
}

func (p Producto) GetStock() int {
	return p.stock
}

func (p Producto) GetCategoria() string {
	return p.categoria
}

// SetPrecio modifica el precio únicamente si el nuevo valor es válido.
func (p *Producto) SetPrecio(precio float64) error {
	if precio <= 0 {
		return errors.New("el precio debe ser mayor que cero")
	}

	p.precio = precio
	return nil
}

// SetStock permite actualizar el inventario sin aceptar valores negativos.
func (p *Producto) SetStock(stock int) error {
	if stock < 0 {
		return errors.New("el stock no puede ser negativo")
	}

	p.stock = stock
	return nil
}

// AgregarStock incrementa las unidades disponibles del producto.
func (p *Producto) AgregarStock(cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor que cero")
	}

	p.stock += cantidad
	return nil
}

// MostrarInfo presenta todos los datos del producto.
func (p Producto) MostrarInfo() {
	fmt.Println("------- PRODUCTO -------")
	fmt.Println("ID:", p.id)
	fmt.Println("Nombre:", p.nombre)
	fmt.Println("Precio:", p.precio)
	fmt.Println("Stock:", p.stock)
	fmt.Println("Categoría:", p.categoria)
}
