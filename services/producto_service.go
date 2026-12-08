package services

import (
	"errors"

	"awesomeProject/models"
)

// ProductoServiceInterface define las operaciones
// que debe implementar el servicio de productos.
type ProductoServiceInterface interface {
	RegistrarProducto(p models.Producto) error
	ListarProductos() []models.Producto
	BuscarProducto(id int) (models.Producto, error)
	EliminarProducto(id int) error
}

// ProductoService administra los productos del Ecommerce.
type ProductoService struct {
	productos []models.Producto
}

// NuevoProductoService inicializa el servicio de productos.
func NuevoProductoService() *ProductoService {
	return &ProductoService{
		productos: []models.Producto{},
	}
}

// RegistrarProducto valida y almacena un nuevo producto.
func (s *ProductoService) RegistrarProducto(p models.Producto) error {

	if p.GetID() <= 0 {
		return errors.New("el ID del producto no es válido")
	}

	if p.GetNombre() == "" {
		return errors.New("el nombre del producto es obligatorio")
	}

	if p.GetPrecio() <= 0 {
		return errors.New("el precio del producto no es válido")
	}

	// Evita registrar productos con identificadores repetidos.
	for _, producto := range s.productos {
		if producto.GetID() == p.GetID() {
			return errors.New("ya existe un producto con ese ID")
		}
	}

	s.productos = append(s.productos, p)

	return nil
}

// ListarProductos devuelve todos los productos registrados.
func (s ProductoService) ListarProductos() []models.Producto {
	return append([]models.Producto(nil), s.productos...)
}

// BuscarProducto localiza un producto mediante su identificador.
func (s ProductoService) BuscarProducto(id int) (models.Producto, error) {

	if id <= 0 {
		return models.Producto{}, errors.New("el ID debe ser mayor que cero")
	}

	for _, producto := range s.productos {
		if producto.GetID() == id {
			return producto, nil
		}
	}

	return models.Producto{}, errors.New("producto no encontrado")
}

// EliminarProducto elimina un producto utilizando su ID.
func (s *ProductoService) EliminarProducto(id int) error {

	if id <= 0 {
		return errors.New("el ID debe ser mayor que cero")
	}

	for i, producto := range s.productos {
		if producto.GetID() == id {

			// Se unen los elementos anteriores y posteriores al producto.
			s.productos = append(
				s.productos[:i],
				s.productos[i+1:]...,
			)

			return nil
		}
	}

	return errors.New("producto no encontrado")
}
