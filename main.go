package main

import (
	"fmt"
	"loteim/carrito"
	"loteim/clientes"
	"loteim/concurrencia"
	"loteim/gestion_clientes"
	"loteim/gestion_materiales"
	"loteim/materiales"
	"loteim/modelos"
	"loteim/pedidos"
	"loteim/productos"
	"loteim/servicios_web"
	"loteim/ventas"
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

	// CATALOGO DEL CLIENTE
	// Aquí comienza la gestión de clientes.
	cliente, err := clientes.NuevoCliente(
		"1234567890",
		"Nombre del cliente",
		"correo@ejemplo.com",
		"0991234567",
	)

	if err != nil {
		fmt.Println("Error al crear el cliente:", err)
		return
	}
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

	// Creamos un segundo cliente con la misma identificación.
	segundoCliente, err := clientes.NuevoCliente(
		"1234567890",
		"Cliente de prueba",
		"prueba@correo.com",
		"0991234567",
	)

	if err != nil {
		fmt.Println("Error al crear el cliente:", err)
	} else {
		// Intentamos registrar el segundo cliente.
		catalogoClientes, err = gestion_clientes.RegistrarCliente(
			catalogoClientes,
			segundoCliente,
		)

		if err != nil {
			fmt.Println("Error al registrar el segundo cliente:", err)
		} else {
			fmt.Println("Segundo cliente registrado correctamente.")
		}
	}

	// Mostramos el catálogo.
	gestion_clientes.MostrarClientes(catalogoClientes)

	// Buscamos un cliente utilizando su identificacion.
	clienteEncontrado, err := gestion_clientes.BuscarCliente(catalogoClientes, "1234567890")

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
		"1234567890",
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
		"1234567890",
	)

	// Mostramos el nuevo nombre.
	if err == nil {
		fmt.Println("Nombre actualizado:", clienteEncontrado.GetNombre())
	}

	// Intentamos actualizar el nombre con un valor vacio.
	err = gestion_clientes.ActualizarNombre(
		catalogoClientes,
		"1234567890",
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
		"1234567890",
		"juancarlos@gmail.com",
	)
	if err != nil {
		fmt.Println("Error al actualizar correo:", err)
	} else {
		fmt.Println("\nCorreo actualizado correctamente.")
	}

	// Buscamos nuevamente al cliente.
	clienteEncontrado, err = gestion_clientes.BuscarCliente(
		catalogoClientes,
		"1234567890",
	)

	// Mostramos el nuevo correo.
	if err == nil {
		fmt.Println("Nuevo correo:", clienteEncontrado.GetCorreo())
	}

	// Actualizamos el telefono del cliente.
	err = gestion_clientes.ActualizarTelefono(
		catalogoClientes,
		"1234567890",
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
		"1234567890",
	)

	// Mostramos el nuevo telefono.
	if err == nil {
		fmt.Println("Nuevo telefono:", clienteEncontrado.GetTelefono())
	}

	// Eliminamos un cliente utilizando su identificacion.
	catalogoClientes, err = gestion_clientes.EliminarCliente(
		catalogoClientes,
		"1234567890",
	)

	// Comprobamos si ocurrio algun error.
	if err != nil {
		fmt.Println("Error al eliminar cliente:", err)
	} else {
		fmt.Println("\nCliente eliminado correctamente.")
	}

	// Mostramos el catalogo actualizado.
	gestion_clientes.MostrarClientes(catalogoClientes)

	// Volvemos a registrar el cliente para las pruebas del servicio web.
	catalogoClientes, err = gestion_clientes.RegistrarCliente(catalogoClientes, cliente)

	if err != nil {
		fmt.Println("Error al preparar el cliente para el servidor:", err)
	}

	// CATALOGO DE INVENTARIO DE MATERIALES

	// ========================================
	// PRUEBAS DEL MODULO DE INVENTARIO
	// ========================================

	// Creamos una lista para almacenar los materiales.
	var catalogoMateriales []*materiales.Material

	// Creamos un nuevo material.
	materialTela, err := materiales.NuevoMaterial(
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
	if err != nil {
		fmt.Println("Error al crear el material:", err)
	} else {
		fmt.Println("Material creado correctamente.")
	}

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

	// Volvemos a registrar el material para las pruebas del servicio web.
	catalogoMateriales, err = gestion_materiales.RegistrarMaterial(
		catalogoMateriales,
		materialTela,
	)

	if err != nil {
		fmt.Println("Error al preparar el material para el servidor:", err)
	}

	fmt.Println("\n===== VERIFICACION DE MATERIALES =====")
	fmt.Println("Cantidad de materiales:", len(catalogoMateriales))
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

	// Buscamos el producto P002 en el catálogo.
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

	// ==========================================
	// PRUEBA DEL MODULO DE PEDIDOS
	// ==========================================

	// Creamos los catalogos de pedidos y ventas.
	var catalogoPedidos []*pedidos.Pedido
	var catalogoVentas []*ventas.Venta

	// Creamos un pedido con el cliente y el carrito existentes.
	pedido, err := pedidos.NuevoPedido("PED001", cliente, miCarrito)

	if err != nil {
		fmt.Println("Error al crear el pedido:", err)
	} else {
		fmt.Println("\nPedido creado correctamente.")

		// Calculamos el total del pedido.
		err = pedido.CalcularTotalPedido()

		if err != nil {
			fmt.Println("Error al calcular el pedido:", err)
		} else {
			// Mostramos el resumen mediante la interfaz.
			pedidos.MostrarResumenPedido(pedido)

			// Registramos el pedido en el catalogo.
			catalogoPedidos, err = pedidos.RegistrarPedido(catalogoPedidos, pedido)

			if err != nil {
				fmt.Println("Error al registrar el pedido:", err)
			} else {
				fmt.Println("Pedido registrado en el catalogo correctamente.")

				// Mostramos todos los pedidos registrados.
				pedidos.MostrarPedidos(catalogoPedidos)

				// Buscamos el pedido utilizando su codigo.
				pedidoEncontrado, err := pedidos.BuscarPedido(catalogoPedidos, "PED001")

				if err != nil {
					fmt.Println("Error al buscar el pedido:", err)
				} else {
					fmt.Println("\nPedido encontrado correctamente.")
					fmt.Println("Codigo:", pedidoEncontrado.GetCodigo())
					fmt.Println("Cliente:", pedidoEncontrado.GetCliente().GetNombre())
					fmt.Println("Total:", pedidoEncontrado.GetTotal())
					fmt.Println("Estado:", pedidoEncontrado.GetEstado())
				}

				// Intentamos registrar otro pedido con el mismo codigo.
				// Esta prueba se realiza antes de eliminar el pedido original.
				pedidoDuplicado, errDuplicado := pedidos.NuevoPedido("PED001", cliente, miCarrito)

				if errDuplicado != nil {
					fmt.Println("Error al crear el pedido duplicado:", errDuplicado)
				} else {
					_, errDuplicado = pedidos.RegistrarPedido(catalogoPedidos, pedidoDuplicado)

					if errDuplicado != nil {
						fmt.Println("Validacion de pedido duplicado:", errDuplicado)
					} else {
						fmt.Println("Error: se permitio registrar un codigo de pedido duplicado.")
					}
				}

				// Actualizamos el estado del pedido.
				err = pedidos.ActualizarEstadoPedido(catalogoPedidos, "PED001", "En preparación")

				if err != nil {
					fmt.Println("Error al actualizar el pedido:", err)
				} else {
					fmt.Println("\nEstado del pedido actualizado correctamente.")
				}

				// Creamos una venta solamente si el pedido tiene un total valido.
				venta, errVenta := ventas.NuevaVenta("VEN001", pedido)

				if errVenta != nil {
					fmt.Println("Error al crear la venta:", errVenta)
				} else {
					fmt.Println("\nVenta creada correctamente.")
					ventas.MostrarResumenVenta(venta)

					// Registramos la venta en el catalogo.
					catalogoVentas, err = ventas.RegistrarVenta(catalogoVentas, venta)

					if err != nil {
						fmt.Println("Error al registrar la venta:", err)
					} else {
						fmt.Println("Venta registrada correctamente.")

						// Mostramos las ventas registradas.
						fmt.Println("\n========== LISTADO DE VENTAS ==========")
						ventas.MostrarVentas(catalogoVentas)

						// Buscamos una venta utilizando su codigo.
						ventaEncontrada, err := ventas.BuscarVenta(catalogoVentas, "VEN001")

						if err != nil {
							fmt.Println("Error al buscar la venta:", err)
						} else {
							fmt.Println("\nVenta encontrada correctamente.")
							fmt.Println("Codigo:", ventaEncontrada.GetCodigo())
							fmt.Println("Total:", ventaEncontrada.GetTotal())
							fmt.Println("Estado:", ventaEncontrada.GetEstado())

							// Actualizamos el estado de la venta.
							err = ventas.ActualizarEstadoVenta(catalogoVentas, "VEN001", "Completada")

							if err != nil {
								fmt.Println("Error al actualizar la venta:", err)
							} else {
								fmt.Println("\nEstado de la venta actualizado correctamente.")

								// Buscamos nuevamente la venta para comprobar el cambio.
								ventaEncontrada, err = ventas.BuscarVenta(catalogoVentas, "VEN001")

								if err != nil {
									fmt.Println("Error al consultar la venta:", err)
								} else {
									fmt.Println("Nuevo estado de la venta:", ventaEncontrada.GetEstado())
								}
							}
						}

						// Eliminamos la venta del catalogo.
						catalogoVentas, err = ventas.EliminarVenta(catalogoVentas, "VEN001")

						if err != nil {
							fmt.Println("Error al eliminar la venta:", err)
						} else {
							fmt.Println("\nVenta eliminada correctamente.")
						}

						// Comprobamos que ya no existan ventas registradas.
						fmt.Println("\n========== VENTAS DESPUES DE ELIMINAR ==========")
						ventas.MostrarVentas(catalogoVentas)
					}
					// Volvemos a registrar la venta para las pruebas del servicio web.
					catalogoVentas, err = ventas.RegistrarVenta(catalogoVentas, venta)

					if err != nil {
						fmt.Println("Error al preparar la venta para el servidor:", err)
					}
				}

				// Buscamos nuevamente el pedido para comprobar su estado.
				pedidoEncontrado, err = pedidos.BuscarPedido(catalogoPedidos, "PED001")

				if err != nil {
					fmt.Println("Error al consultar el pedido:", err)
				} else {
					fmt.Println("Estado actual del pedido:", pedidoEncontrado.GetEstado())
				}

				// Eliminamos el pedido del catalogo.
				catalogoPedidos, err = pedidos.EliminarPedido(catalogoPedidos, "PED001")

				if err != nil {
					fmt.Println("Error al eliminar el pedido:", err)
				} else {
					fmt.Println("\nPedido eliminado correctamente.")
				}

				// Mostramos el catalogo actualizado.
				pedidos.MostrarPedidos(catalogoPedidos)

				// Volvemos a registrar el pedido para las pruebas del servicio web.
				catalogoPedidos, err = pedidos.RegistrarPedido(catalogoPedidos, pedido)

				if err != nil {
					fmt.Println("Error al preparar el pedido para el servidor:", err)
				}
			}
		}
	}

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
	fmt.Println("\n===== PRUEBA DE CONCURRENCIA =====")
	concurrencia.EjecutarConsulta()
	fmt.Println("\n===== PRUEBA DE CHANNELS =====")
	concurrencia.EnviarResultado()
	// Verificamos los materiales antes de iniciar el servidor.
	fmt.Println("\n===== VERIFICACION FINAL DE MATERIALES =====")
	fmt.Println("Cantidad de materiales:", len(catalogoMateriales))
	gestion_materiales.MostrarMateriales(catalogoMateriales)

	fmt.Println("\n===== VERIFICACION DE PEDIDOS =====")
	fmt.Println("Cantidad de pedidos:", len(catalogoPedidos))
	pedidos.MostrarPedidos(catalogoPedidos)

	// Verificamos las ventas antes de iniciar el servidor.
	fmt.Println("\n===== VERIFICACION FINAL DE VENTAS =====")
	fmt.Println("Cantidad de ventas:", len(catalogoVentas))
	ventas.MostrarVentas(catalogoVentas)

	// Iniciar el servidor web de LOTEIM.
	servicios_web.IniciarServidor(catalogo, &catalogoClientes, &catalogoMateriales, &catalogoPedidos, &catalogoVentas)
}
