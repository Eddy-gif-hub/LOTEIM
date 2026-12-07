package gestion_clientes

import (
	"errors"
	"fmt"
	"loteim/clientes"
)

// RegistrarCliente agrega un cliente al catalogo.
// Comprueba que su identificacion no este repetida.
func RegistrarCliente(lista []*clientes.Cliente, nuevo *clientes.Cliente) ([]*clientes.Cliente, error) {

	if nuevo == nil {
		return lista, errors.New("el cliente no puede estar vacio")
	}

	for _, cliente := range lista {

		if cliente == nil {
			continue
		}

		if cliente.GetIdentificacion() == nuevo.GetIdentificacion() {
			return lista, errors.New("la identificacion ya esta registrada")
		}
	}

	lista = append(lista, nuevo)

	return lista, nil
}

// MostrarClientes muestra todos los clientes registrados.
func MostrarClientes(lista []*clientes.Cliente) {

	if len(lista) == 0 {
		fmt.Println("No hay clientes registrados.")
		return
	}

	fmt.Println("\n===== CATALOGO DE CLIENTES =====")

	for _, cliente := range lista {

		if cliente == nil {
			continue
		}

		fmt.Println("Identificacion:", cliente.GetIdentificacion())
		fmt.Println("Nombre:", cliente.GetNombre())
		fmt.Println("Correo:", cliente.GetCorreo())
		fmt.Println("Telefono:", cliente.GetTelefono())
		fmt.Println("--------------------------------")
	}
}

// BuscarCliente busca un cliente utilizando su identificacion.
func BuscarCliente(lista []*clientes.Cliente, identificacion string) (*clientes.Cliente, error) {

	for _, cliente := range lista {

		if cliente == nil {
			continue
		}

		if cliente.GetIdentificacion() == identificacion {
			return cliente, nil
		}
	}

	return nil, errors.New("cliente no encontrado")
}

// ActualizarNombre modifica el nombre de un cliente.
func ActualizarNombre(lista []*clientes.Cliente, identificacion string, nuevoNombre string) error {
	// Buscamos el cliente utilizando su identificacion.
	cliente, err := BuscarCliente(lista, identificacion)

	// Comprobamos si el cliente existe.
	if err != nil {
		return err
	}
	// Modificamos el nombre utilizando el setter.
	err = cliente.SetNombre(nuevoNombre)

	// Comprobamos si el nuevo nombre es valido.
	if err != nil {
		return err
	}

	// Confirmamos que el nombre fue actualizado.
	return nil
}

// ActualizarCorreo modifica el correo de un cliente.
func ActualizarCorreo(lista []*clientes.Cliente, identificacion string, nuevoCorreo string) error {
	// Buscamos el cliente utilizando su identificacion.
	cliente, err := BuscarCliente(lista, identificacion)

	// Comprobamos si el cliente existe.
	if err != nil {
		return err
	}
	// Modificamos el correo utilizando el setter.
	err = cliente.SetCorreo(nuevoCorreo)

	// Comprobamos si el nuevo correo es valido.
	if err != nil {
		return err
	}

	// Confirmamos que el correo fue actualizado.
	return nil
}

// ActualizarTelefono modifica el telefono de un cliente.
func ActualizarTelefono(lista []*clientes.Cliente, identificacion string, nuevoTelefono string) error {
	// Buscamos el cliente utilizando su identificacion.
	cliente, err := BuscarCliente(lista, identificacion)

	// Comprobamos si el cliente existe.
	if err != nil {
		return err
	}
	// Modificamos el telefono utilizando el setter.
	err = cliente.SetTelefono(nuevoTelefono)

	// Comprobamos si el nuevo telefono es valido.
	if err != nil {
		return err
	}

	// Confirmamos que el telefono fue actualizado.
	return nil
}

// EliminarCliente elimina un cliente utilizando su identificacion.
func EliminarCliente(lista []*clientes.Cliente, identificacion string) ([]*clientes.Cliente, error) {

	var nuevaLista []*clientes.Cliente
	encontrado := false

	for _, cliente := range lista {

		if cliente != nil && cliente.GetIdentificacion() == identificacion {
			encontrado = true
		} else {
			nuevaLista = append(nuevaLista, cliente)
		}
	}

	if !encontrado {
		return lista, errors.New("cliente no encontrado")
	}

	return nuevaLista, nil
}
