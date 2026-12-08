package models

import "fmt"

// Cliente representa la información de un cliente.
// Sus atributos son privados para aplicar encapsulación.
type Cliente struct {
	id        int
	nombre    string
	correo    string
	telefono  string
	direccion string
}

// NuevoCliente crea un cliente con sus datos iniciales.
func NuevoCliente(id int, nombre, correo, telefono, direccion string) *Cliente {
	return &Cliente{
		id:        id,
		nombre:    nombre,
		correo:    correo,
		telefono:  telefono,
		direccion: direccion,
	}
}

// Métodos Getters para consultar los atributos privados.
func (c *Cliente) GetID() int {
	return c.id
}

func (c *Cliente) GetNombre() string {
	return c.nombre
}

func (c *Cliente) GetCorreo() string {
	return c.correo
}

func (c *Cliente) GetTelefono() string {
	return c.telefono
}

func (c *Cliente) GetDireccion() string {
	return c.direccion
}

// Métodos Setters para modificar los atributos de forma controlada.
func (c *Cliente) SetNombre(nombre string) {
	c.nombre = nombre
}

func (c *Cliente) SetCorreo(correo string) {
	c.correo = correo
}

func (c *Cliente) SetTelefono(telefono string) {
	c.telefono = telefono
}

func (c *Cliente) SetDireccion(direccion string) {
	c.direccion = direccion
}

// MostrarInfo presenta los datos del cliente.
func (c *Cliente) MostrarInfo() {
	fmt.Println("------- CLIENTE -------")
	fmt.Println("ID:", c.id)
	fmt.Println("Nombre:", c.nombre)
	fmt.Println("Correo:", c.correo)
	fmt.Println("Telefono:", c.telefono)
	fmt.Println("Direccion:", c.direccion)
}
