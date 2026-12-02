package main

import (
	"fmt"
	"loteim/carrito"
	"loteim/clientes"
	"loteim/gestion_clientes"
	"loteim/gestion_materiales"
	"loteim/materiales"
	"loteim/modelos"
	"loteim/productos"
)

func main() {

	// Mostramos el nombre del sistema.
	fmt.Println("================================")
	fmt.Println("        SISTEMA LOTEIM")
	fmt.Println("       GESTION E-COMMERCE")
	fmt.Println("================================")

	// Creamos un nuevo producto.
	producto := modelos.NuevoProducto(
		"P001",
		"Cortina Zebra",
		"Cortinas",
	)

	// Establecemos el precio utilizando el setter.
	err := producto.SetPrecio(50)

	// Comprobamos si ocurrió algún error.
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Creamos una lista vacia para almacenar los productos.
	var catalogo []*modelos.Producto

	// Registramos el primer producto en el catalogo.
	catalogo, err = productos.RegistrarProducto(catalogo, producto)

	// Comprobamos si ocurrio algun error durante el registro.
	if err != nil {
		fmt.Println("Error al registrar:", err)
		return
	}

	// Mostramos la confirmacion del registro.
	fmt.Println("Producto registrado correctamente.")

	// Creamos otro producto utilizando el mismo codigo.
	productoDuplicado := modelos.NuevoProducto(
		"P001",
		"Cortina Romana",
		"Cortinas",
	)

	// Intentamos registrar el producto duplicado.
	catalogo, err = productos.RegistrarProducto(catalogo, productoDuplicado)

	// Comprobamos si el sistema detecto el codigo repetido.
	if err != nil {
		fmt.Println("No se pudo registrar:", err)
	}

	// Mostramos todos los productos del catalogo.
	productos.MostrarProductos(catalogo)

	// Buscamos un producto utilizando su codigo.
	productoEncontrado, err := productos.BuscarProducto(catalogo, "P001")

	// Comprobamos si el producto fue encontrado.
	if err != nil {
		fmt.Println("Error en la busqueda:", err)
	} else {
		// Mostramos los datos del producto encontrado.
		fmt.Println("\n===== PRODUCTO ENCONTRADO =====")
		fmt.Println("Codigo:", productoEncontrado.GetCodigo())
		fmt.Println("Nombre:", productoEncontrado.GetNombre())
		fmt.Println("Categoria:", productoEncontrado.GetCategoria())
		fmt.Println("Precio:", productoEncontrado.GetPrecio())
	}

	// Actualizamos el precio de Cortina Zebra.
	err = productos.ActualizarPrecio(catalogo, "P001", 65)

	// Comprobamos si ocurrio algun error.
	if err != nil {
		fmt.Println("Error al actualizar:", err)
	} else {
		fmt.Println("\nPrecio actualizado correctamente.")
	}

	// Consultamos nuevamente el producto para verificar el cambio.
	productoEncontrado, err = productos.BuscarProducto(catalogo, "P001")

	if err == nil {
		fmt.Println("Producto:", productoEncontrado.GetNombre())
		fmt.Println("Nuevo precio:", productoEncontrado.GetPrecio())
	}

	// ELIMINAMOS EL PRODUCTO UTILIZANDO SU CODIGO.
	catalogo, err = productos.EliminarProducto(catalogo, "P001")

	// Comprobamos si ocurrio algun error.
	if err != nil {
		fmt.Println("Error al eliminar:", err)
	} else {
		fmt.Println("\nProducto eliminado correctamente.")
	}

	// Mostramos el catalogo actualizado.
	productos.MostrarProductos(catalogo)

	// Aquí está todo tu código de productos.

	// Aquí comienza la gestión de clientes.
	cliente := clientes.NuevoCliente(
		"1723456789",
		"Juan Perez",
		"juan@gmail.com",
		"0991234567",
	)

	// Creamos el catálogo de clientes.
	var catalogoClientes []*clientes.Cliente

	// Registramos el cliente.
	catalogoClientes, err = gestion_clientes.RegistrarCliente(catalogoClientes, cliente)

	// Comprobamos el resultado.
	if err != nil {
		fmt.Println("Error al registrar cliente:", err)
	} else {
		fmt.Println("Cliente registrado correctamente.")
	}

	// Creamos un segundo cliente con la misma identificacion.
	clienteDuplicado := clientes.NuevoCliente(
		"1723456789",
		"Maria Lopez",
		"maria@gmail.com",
		"0987654321",
	)

	// Intentamos registrar el segundo cliente.
	catalogoClientes, err = gestion_clientes.RegistrarCliente(catalogoClientes, clienteDuplicado)

	// Comprobamos si la identificacion esta repetida.
	if err != nil {
		fmt.Println("No se pudo registrar:", err)
	}

	// Mostramos el catálogo.
	gestion_clientes.MostrarClientes(catalogoClientes)

	// Buscamos un cliente utilizando su identificacion.
	clienteEncontrado, err := gestion_clientes.BuscarCliente(catalogoClientes, "1723456789")

	// Comprobamos si el cliente fue encontrado.
	if err != nil {
		fmt.Println("Error en la busqueda:", err)
	} else {

		// Mostramos los datos del cliente encontrado.
		fmt.Println("\n===== CLIENTE ENCONTRADO =====")
		fmt.Println("Identificacion:", clienteEncontrado.GetIdentificacion())
		fmt.Println("Nombre:", clienteEncontrado.GetNombre())
		fmt.Println("Correo:", clienteEncontrado.GetCorreo())
		fmt.Println("Telefono:", clienteEncontrado.GetTelefono())
	}

	// Actualizamos el nombre del cliente.
	err = gestion_clientes.ActualizarNombre(
		catalogoClientes,
		"1723456789",
		"Juan Carlos Perez",
	)

	// Comprobamos si ocurrio algun error.
	if err != nil {
		fmt.Println("Error al actualizar:", err)
	} else {
		fmt.Println("\nNombre actualizado correctamente.")
	}

	// Buscamos nuevamente al cliente para verificar el cambio.
	clienteEncontrado, err = gestion_clientes.BuscarCliente(
		catalogoClientes,
		"1723456789",
	)

	// Mostramos el nuevo nombre.
	if err == nil {
		fmt.Println("Nombre actualizado:", clienteEncontrado.GetNombre())
	}

	// Intentamos actualizar el nombre con un valor vacio.
	err = gestion_clientes.ActualizarNombre(
		catalogoClientes,
		"1723456789",
		"",
	)

	// Comprobamos si ocurrio algun error.
	if err != nil {
		fmt.Println("Error al actualizar:", err)
	} else {
		fmt.Println("Nombre actualizado correctamente.")
	}

	// Actualizamos el correo del cliente.
	err = gestion_clientes.ActualizarCorreo(
		catalogoClientes,
		"1723456789",
		"juancarlos@gmail.com",
	)

	// Comprobamos si ocurrio algun error.
	if err != nil {
		fmt.Println("Error al actualizar correo:", err)
	} else {
		fmt.Println("\nCorreo actualizado correctamente.")
	}

	// Buscamos nuevamente al cliente.
	clienteEncontrado, err = gestion_clientes.BuscarCliente(
		catalogoClientes,
		"1723456789",
	)

	// Mostramos el nuevo correo.
	if err == nil {
		fmt.Println("Nuevo correo:", clienteEncontrado.GetCorreo())
	}

	// Actualizamos el telefono del cliente.
	err = gestion_clientes.ActualizarTelefono(
		catalogoClientes,
		"1723456789",
		"0987654321",
	)

	// Comprobamos si ocurrio algun error.
	if err != nil {
		fmt.Println("Error al actualizar telefono:", err)
	} else {
		fmt.Println("\nTelefono actualizado correctamente.")
	}

	// Buscamos nuevamente al cliente.
	clienteEncontrado, err = gestion_clientes.BuscarCliente(
		catalogoClientes,
		"1723456789",
	)

	// Mostramos el nuevo telefono.
	if err == nil {
		fmt.Println("Nuevo telefono:", clienteEncontrado.GetTelefono())
	}

	// Eliminamos un cliente utilizando su identificacion.
	catalogoClientes, err = gestion_clientes.EliminarCliente(
		catalogoClientes,
		"1723456789",
	)

	// Comprobamos si ocurrio algun error.
	if err != nil {
		fmt.Println("Error al eliminar cliente:", err)
	} else {
		fmt.Println("\nCliente eliminado correctamente.")
	}

	// Mostramos el catalogo actualizado.
	gestion_clientes.MostrarClientes(catalogoClientes)

	// ========================================
	// PRUEBAS DEL MODULO DE INVENTARIO
	// ========================================

	// Creamos una lista para almacenar los materiales.
	var catalogoMateriales []*materiales.Material

	// Creamos un nuevo material.
	materialTela := materiales.NuevoMaterial(
		"MAT001",
		"Tela blanca",
		"metros",
		20,
	)

	// Registramos el material en el inventario.
	catalogoMateriales, errMaterial := gestion_materiales.RegistrarMaterial(
		catalogoMateriales,
		materialTela,
	)

	// Comprobamos si ocurrió algún error.
	if errMaterial != nil {
		fmt.Println("Error al registrar material:", errMaterial)
	} else {
		fmt.Println("\nMaterial registrado correctamente.")
	}

	// Mostramos el inventario registrado.
	gestion_materiales.MostrarMateriales(catalogoMateriales)

	// Buscamos un material mediante su código.
	materialEncontrado, errBusqueda := gestion_materiales.BuscarMaterial(
		catalogoMateriales,
		"MAT001",
	)

	// Comprobamos si encontramos el material.
	if errBusqueda != nil {
		fmt.Println("Error al buscar material:", errBusqueda)
	} else {
		fmt.Println("\nMaterial encontrado:", materialEncontrado.GetNombre())
	}

	// Actualizamos la cantidad disponible del material.
	errActualizacion := gestion_materiales.ActualizarCantidad(
		catalogoMateriales,
		"MAT001",
		35,
	)

	// Comprobamos si ocurrió algún error.
	if errActualizacion != nil {
		fmt.Println("Error al actualizar cantidad:", errActualizacion)
	} else {
		fmt.Println("\nCantidad actualizada correctamente.")
	}

	// Mostramos nuevamente el inventario.
	gestion_materiales.MostrarMateriales(catalogoMateriales)

	// Probamos actualizar la cantidad con un valor negativo.
	errActualizacion = gestion_materiales.ActualizarCantidad(
		catalogoMateriales,
		"MAT001",
		-10,
	)

	// Comprobamos si el sistema rechaza la cantidad.
	if errActualizacion != nil {
		fmt.Println("\nValidacion correcta:", errActualizacion)
	} else {
		fmt.Println("\nLa cantidad se actualizo incorrectamente.")
	}

	// Mostramos nuevamente el inventario.
	gestion_materiales.MostrarMateriales(catalogoMateriales)

	// Eliminamos un material mediante su codigo.
	catalogoMateriales, errEliminacion := gestion_materiales.EliminarMaterial(
		catalogoMateriales,
		"MAT001",
	)

	// Comprobamos si ocurrio algun error.
	if errEliminacion != nil {
		fmt.Println("\nError al eliminar material:", errEliminacion)
	} else {
		fmt.Println("\nMaterial eliminado correctamente.")
	}

	// Mostramos el inventario actualizado.
	gestion_materiales.MostrarMateriales(catalogoMateriales)

	// ========================================
	// REGISTRAR PRODUCTO PARA LA PRUEBA
	// ========================================

	productoPrueba := modelos.NuevoProducto(
		"P002",
		"Cortina Zebra",
		"Cortinas",
	)

	errPrecio := productoPrueba.SetPrecio(50)

	if errPrecio != nil {
		fmt.Println("Error al establecer precio:", errPrecio)
	} else {
		var errRegistro error

		catalogo, errRegistro = productos.RegistrarProducto(
			catalogo,
			productoPrueba,
		)

		if errRegistro != nil {
			fmt.Println("Error al registrar producto:", errRegistro)
		} else {
			fmt.Println("\nProducto de prueba registrado correctamente.")
		}
	}

	// ========================================
	// PRUEBAS DEL MODULO DE CARRITO
	// ========================================

	// Creamos un carrito vacío.
	miCarrito := carrito.NuevoCarrito()

	// Buscamos el producto P001 en el catálogo.
	productoCarrito, errCarrito := productos.BuscarProducto(catalogo, "P002")

	// Comprobamos si encontramos el producto.
	if errCarrito != nil {
		fmt.Println("\nError al buscar producto para el carrito:", errCarrito)
	} else {

		// Agregamos dos unidades al carrito.
		errCarrito = miCarrito.AgregarProducto(productoCarrito, 2)

		if errCarrito != nil {
			fmt.Println("Error al agregar producto:", errCarrito)
		} else {
			fmt.Println("\nProducto agregado al carrito correctamente.")
		}

		// Mostramos el carrito.
		miCarrito.MostrarCarrito()

		// Calculamos el total de la compra.
		fmt.Println("Total de la compra:", miCarrito.CalcularTotal())
	}

	// Actualizamos la cantidad del producto en el carrito.
	errActualizacionCarrito := miCarrito.ActualizarCantidadProducto(
		"P002",
		3,
	)

	if errActualizacionCarrito != nil {
		fmt.Println("Error al actualizar carrito:", errActualizacionCarrito)
	} else {
		fmt.Println("\nCantidad del carrito actualizada correctamente.")
	}

	// Mostramos el carrito actualizado.
	miCarrito.MostrarCarrito()

	// Calculamos el nuevo total.
	fmt.Println("Nuevo total:", miCarrito.CalcularTotal())

	// Eliminamos el producto del carrito.
	errEliminacionCarrito := miCarrito.EliminarProducto("P002")

	// Comprobamos si ocurrio algun error.
	if errEliminacionCarrito != nil {
		fmt.Println("Error al eliminar del carrito:", errEliminacionCarrito)
	} else {
		fmt.Println("\nProducto eliminado del carrito correctamente.")
	}

	// Mostramos el carrito actualizado.
	miCarrito.MostrarCarrito()

	// Comprobamos el total despues de eliminar el producto.
	fmt.Println("Total despues de eliminar:", miCarrito.CalcularTotal())

}
