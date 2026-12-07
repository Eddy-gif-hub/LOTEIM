package clientes

import (
	"errors"
	"strings"
)

// Cliente representa a una persona que compra productos en LOTEIM.
type Cliente struct {
	identificacion string
	nombre         string
	correo         string
	telefono       string
}

// NuevoCliente crea un cliente con sus datos iniciales.
func NuevoCliente(identificacion, nombre, correo, telefono string) (*Cliente, error) {

	if identificacion == "" {
		return nil, errors.New("la identificacion no puede estar vacia")
	}

	if nombre == "" {
		return nil, errors.New("el nombre no puede estar vacio")
	}

	if correo == "" {
		return nil, errors.New("el correo no puede estar vacio")
	}

	if !strings.Contains(correo, "@") {
		return nil, errors.New("el correo debe contener @")
	}

	if telefono == "" {
		return nil, errors.New("el telefono no puede estar vacio")
	}

	return &Cliente{
		identificacion: identificacion,
		nombre:         nombre,
		correo:         correo,
		telefono:       telefono,
	}, nil
}

// GetIdentificacion permite consultar la identificacion del cliente.
func (c *Cliente) GetIdentificacion() string {
	return c.identificacion
}

// SetIdentificacion permite modificar la identificacion del cliente.
func (c *Cliente) SetIdentificacion(identificacion string) error {

	// Comprobamos que la identificacion no este vacia.
	if identificacion == "" {
		return errors.New("la identificacion no puede estar vacia")
	}

	// Actualizamos la identificacion del cliente.
	c.identificacion = identificacion

	return nil
}

// GetNombre permite consultar el nombre del cliente.
func (c *Cliente) GetNombre() string {
	return c.nombre
}

// SetNombre permite modificar el nombre del cliente.
func (c *Cliente) SetNombre(nombre string) error {

	// Comprobamos que el nombre no este vacio.
	if nombre == "" {
		return errors.New("el nombre no puede estar vacio")
	}

	// Actualizamos el nombre del cliente.
	c.nombre = nombre

	return nil
}

// GetCorreo permite consultar el correo del cliente.
func (c *Cliente) GetCorreo() string {
	return c.correo
}

// SetCorreo permite modificar el correo del cliente.
func (c *Cliente) SetCorreo(correo string) error {

	// Comprobamos que el correo no este vacio.
	if correo == "" {
		return errors.New("el correo no puede estar vacio")
	}

	// Comprobamos que tenga un formato basico de correo.
	if !strings.Contains(correo, "@") {
		return errors.New("el correo debe contener @")
	}

	// Actualizamos el correo del cliente.
	c.correo = correo

	return nil
}

// GetTelefono permite consultar el telefono del cliente.
func (c *Cliente) GetTelefono() string {
	return c.telefono
}

// SetTelefono permite modificar el telefono del cliente.
func (c *Cliente) SetTelefono(telefono string) error {

	// Comprobamos que el telefono no este vacio.
	if telefono == "" {
		return errors.New("el telefono no puede estar vacio")
	}

	// Actualizamos el telefono del cliente.
	c.telefono = telefono

	return nil
}
