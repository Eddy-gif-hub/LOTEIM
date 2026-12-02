package gestion_clientes

import (
	"errors"
	"fmt"
	"loteim/clientes"
)

// RegistrarCliente agrega un cliente al catalogo.
// Comprueba que su identificacion no este repetida.
func RegistrarCliente(lista []*clientes.Cliente, nuevo *clientes.Cliente) ([]*clientes.Cliente, error) {
	// Recorremos los clientes que ya estan registrados.
	for _, cliente := range lista {

		// Comparamos las identificaciones.
		if cliente.GetIdentificacion() == nuevo.GetIdentificacion() {

			// Si la identificacion existe, devolvemos un error.
			return lista, errors.New("la identificacion ya esta registrada")
		}
	}
	// Si la identificacion no esta repetida, agregamos el cliente.
	lista = append(lista, nuevo)

	// Devolvemos la lista actualizada y sin errores.
	return lista, nil
}

// MostrarClientes muestra todos los clientes registrados.
func MostrarClientes(lista []*clientes.Cliente) {

	// Comprobamos si no hay clientes registrados.
	if len(lista) == 0 {
		fmt.Println("No hay clientes registrados.")
		return
	}

	// Mostramos el titulo del catalogo.
	fmt.Println("\n===== CATALOGO DE CLIENTES =====")

	// Recorremos todos los clientes registrados.
	for _, cliente := range lista {

		// Mostramos los datos utilizando los getters.
		fmt.Println("Identificacion:", cliente.GetIdentificacion())
		fmt.Println("Nombre:", cliente.GetNombre())
		fmt.Println("Correo:", cliente.GetCorreo())
		fmt.Println("Telefono:", cliente.GetTelefono())
		fmt.Println("--------------------------------")
	}
}

// BuscarCliente busca un cliente utilizando su identificacion.
func BuscarCliente(lista []*clientes.Cliente, identificacion string) (*clientes.Cliente, error) {
	// Recorremos todos los clientes registrados.
	for _, cliente := range lista {

		// Comparamos la identificacion del cliente.
		if cliente.GetIdentificacion() == identificacion {

			// Si encontramos coincidencia, devolvemos el cliente.
			return cliente, nil
		}
	}
	// Si terminamos el recorrido y no encontramos al cliente,
	// devolvemos un error.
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
	// Creamos una nueva lista para conservar los clientes.
	var nuevaLista []*clientes.Cliente
	// Variable para comprobar si encontramos al cliente.
	encontrado := false

	// Recorremos todos los clientes registrados.
	for _, cliente := range lista {

		// Comprobamos si encontramos la identificacion que queremos eliminar.
		if cliente.GetIdentificacion() == identificacion {

			// Indicamos que encontramos al cliente.
			encontrado = true

		} else {

			// Conservamos los clientes que no queremos eliminar.
			nuevaLista = append(nuevaLista, cliente)
		}
	}
	// Comprobamos si encontramos al cliente.
	if !encontrado {
		return lista, errors.New("cliente no encontrado")
	}
	// Devolvemos la nueva lista sin el cliente eliminado.
	return nuevaLista, nil
}
