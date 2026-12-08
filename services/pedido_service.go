package services

import (
	"errors"

	"awesomeProject/models"
)

// PedidoServiceInterface define las operaciones
// que debe implementar el servicio de pedidos.
type PedidoServiceInterface interface {
	RegistrarPedido(p models.Pedido) error
	ListarPedidos() []models.Pedido
	BuscarPedido(id int) (models.Pedido, error)
	EliminarPedido(id int) error
}

// PedidoService administra los pedidos del Ecommerce.
type PedidoService struct {
	pedidos []models.Pedido
}

// NuevoPedidoService inicializa el servicio de pedidos.
func NuevoPedidoService() *PedidoService {
	return &PedidoService{
		pedidos: []models.Pedido{},
	}
}

// RegistrarPedido valida y almacena un pedido.
func (s *PedidoService) RegistrarPedido(p models.Pedido) error {

	if p.GetID() <= 0 {
		return errors.New("el ID del pedido no es válido")
	}

	if len(p.GetDetalles()) == 0 {
		return errors.New("no se puede registrar un pedido sin productos")
	}

	// Comprueba que no exista otro pedido con el mismo identificador.
	for _, pedido := range s.pedidos {
		if pedido.GetID() == p.GetID() {
			return errors.New("ya existe un pedido con ese ID")
		}
	}

	s.pedidos = append(s.pedidos, p)

	return nil
}

// ListarPedidos devuelve todos los pedidos registrados.
func (s PedidoService) ListarPedidos() []models.Pedido {
	return append([]models.Pedido(nil), s.pedidos...)
}

// BuscarPedido busca un pedido mediante su identificador.
func (s PedidoService) BuscarPedido(id int) (models.Pedido, error) {

	if id <= 0 {
		return models.Pedido{}, errors.New("el ID debe ser mayor que cero")
	}

	for _, pedido := range s.pedidos {
		if pedido.GetID() == id {
			return pedido, nil
		}
	}

	return models.Pedido{}, errors.New("pedido no encontrado")
}

// EliminarPedido elimina un pedido de la lista.
func (s *PedidoService) EliminarPedido(id int) error {

	if id <= 0 {
		return errors.New("el ID debe ser mayor que cero")
	}

	for i, pedido := range s.pedidos {
		if pedido.GetID() == id {

			// Se reconstruye la lista sin incluir el pedido eliminado.
			s.pedidos = append(
				s.pedidos[:i],
				s.pedidos[i+1:]...,
			)

			return nil
		}
	}

	return errors.New("pedido no encontrado")
}
