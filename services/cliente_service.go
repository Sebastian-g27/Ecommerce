package services

import (
	"awesomeProject/models"
	"errors"
)

// ClienteServiceInterface define las operaciones disponibles
// para administrar los clientes del sistema.
type ClienteServiceInterface interface {
	RegistrarCliente(c *models.Cliente) error
	ListarClientes() []models.Cliente
	BuscarCliente(id int) (models.Cliente, error)
	EliminarCliente(id int) error
}

// ClienteService administra el registro, búsqueda y eliminación de clientes.
type ClienteService struct {
	clientes []models.Cliente
}

// NuevoClienteService crea un servicio para administrar clientes.
func NuevoClienteService() *ClienteService {
	return &ClienteService{
		clientes: []models.Cliente{},
	}
}

// RegistrarCliente agrega un cliente después de validar sus datos.
func (s *ClienteService) RegistrarCliente(c *models.Cliente) error {

	if c.GetID() <= 0 {
		return errors.New("el ID del cliente no es válido")
	}

	if c.GetNombre() == "" {
		return errors.New("el nombre del cliente es obligatorio")
	}

	// Comprueba que no exista otro cliente con el mismo ID.
	for _, cliente := range s.clientes {
		if cliente.GetID() == c.GetID() {
			return errors.New("ya existe un cliente con ese ID")
		}
	}

	s.clientes = append(s.clientes, *c)
	return nil
}

// ListarClientes devuelve una copia de todos los clientes registrados.
func (s ClienteService) ListarClientes() []models.Cliente {
	return append([]models.Cliente(nil), s.clientes...)
}

// BuscarCliente localiza un cliente utilizando su identificador.
func (s ClienteService) BuscarCliente(id int) (models.Cliente, error) {

	if id <= 0 {
		return models.Cliente{}, errors.New("el ID debe ser mayor que cero")
	}

	for _, cliente := range s.clientes {
		if cliente.GetID() == id {
			return cliente, nil
		}
	}

	return models.Cliente{}, errors.New("cliente no encontrado")
}

// EliminarCliente elimina un cliente de la lista mediante su ID.
func (s *ClienteService) EliminarCliente(id int) error {

	if id <= 0 {
		return errors.New("el ID debe ser mayor que cero")
	}

	for i, cliente := range s.clientes {
		if cliente.GetID() == id {

			// Se unen las partes de la lista para eliminar el elemento.
			s.clientes = append(
				s.clientes[:i],
				s.clientes[i+1:]...,
			)

			return nil
		}
	}

	return errors.New("cliente no encontrado")
}
