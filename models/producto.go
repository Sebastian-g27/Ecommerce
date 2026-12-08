package models

import (
	"errors"
	"fmt"
)

// Producto representa un artículo del sistema E-Commerce.
// Sus atributos privados solo pueden modificarse mediante métodos.
type Producto struct {
	id        int
	nombre    string
	precio    float64
	stock     int
	categoria string
}

// NewProducto crea un producto validando sus datos.
func NewProducto(id int, nombre string, precio float64, stock int, categoria string) (Producto, error) {

	if id <= 0 {
		return Producto{}, errors.New("el ID debe ser mayor que cero")
	}

	if nombre == "" {
		return Producto{}, errors.New("el nombre es obligatorio")
	}

	if precio <= 0 {
		return Producto{}, errors.New("el precio debe ser mayor que cero")
	}

	if stock < 0 {
		return Producto{}, errors.New("el stock no puede ser negativo")
	}

	if categoria == "" {
		return Producto{}, errors.New("la categoría es obligatoria")
	}

	return Producto{
		id:        id,
		nombre:    nombre,
		precio:    precio,
		stock:     stock,
		categoria: categoria,
	}, nil
}

// Métodos getter para consultar los atributos.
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

// Permite modificar el precio con una validación.
func (p *Producto) SetPrecio(precio float64) error {
	if precio <= 0 {
		return errors.New("el precio debe ser mayor que cero")
	}

	p.precio = precio
	return nil
}

// Muestra la información del producto.
func (p Producto) MostrarInfo() {
	fmt.Println("------- PRODUCTO -------")
	fmt.Println("ID:", p.id)
	fmt.Println("Nombre:", p.nombre)
	fmt.Println("Precio:", p.precio)
	fmt.Println("Stock:", p.stock)
	fmt.Println("Categoría:", p.categoria)
}
