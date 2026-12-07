package carrito

import (
	"errors"
	"fmt"
	"loteim/modelos"
)

// ItemCarrito representa un producto agregado al carrito.
type ItemCarrito struct {
	// Atributos privados para aplicar encapsulamiento.
	producto *modelos.Producto
	cantidad float64
}

// NuevoItemCarrito crea un nuevo elemento para el carrito.
func NuevoItemCarrito(producto *modelos.Producto, cantidad float64) (*ItemCarrito, error) {

	// Comprueba que exista un producto.
	if producto == nil {
		return nil, errors.New("el producto no puede estar vacio")
	}

	// Comprueba que la cantidad sea mayor que cero.
	if cantidad <= 0 {
		return nil, errors.New("la cantidad debe ser mayor a cero")
	}

	// Crea y devuelve un puntero (*ItemCarrito) al nuevo elemento en memoria, con error nil (sin fallos).
	return &ItemCarrito{
		producto: producto, // Asigna el puntero al producto ya validado.
		cantidad: cantidad, // Asigna la cantidad validada (> 0).
	}, nil
}

// GetProducto permite consultar el producto del carrito.
func (i *ItemCarrito) GetProducto() *modelos.Producto {
	return i.producto
}

// GetCantidad permite consultar la cantidad seleccionada.
func (i *ItemCarrito) GetCantidad() float64 {
	return i.cantidad
}

// SetCantidad permite modificar la cantidad del producto.
func (i *ItemCarrito) SetCantidad(cantidad float64) error {

	// Verifica que la cantidad sea mayor que cero.
	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor a cero")
	}

	// Actualiza la cantidad del producto.
	i.cantidad = cantidad

	return nil
}

// CalcularSubtotal obtiene el subtotal del producto.
func (i *ItemCarrito) CalcularSubtotal() float64 {

	// Multiplica el precio del producto por la cantidad.
	return i.producto.GetPrecio() * i.cantidad
}

// Carrito representa el carrito de compras de un cliente.
type Carrito struct {
	// Lista de productos agregados al carrito.
	items []*ItemCarrito
}

// NuevoCarrito crea un carrito vacío.
func NuevoCarrito() *Carrito {
	return &Carrito{
		items: []*ItemCarrito{},
	}
}

// AgregarProducto incorpora un producto al carrito.
func (c *Carrito) AgregarProducto(producto *modelos.Producto, cantidad float64) error {

	// Verifica que el carrito exista.
	if c == nil {
		return errors.New("el carrito no puede estar vacio")
	}

	// Verifica que el producto exista.
	if producto == nil {
		return errors.New("el producto no puede estar vacio")
	}

	// Comprueba que la cantidad sea mayor que cero.
	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor a cero")
	}

	// Busca si el producto ya esta en el carrito.
	for _, item := range c.items {

		if item == nil || item.GetProducto() == nil {
			continue
		}

		if item.GetProducto().GetCodigo() == producto.GetCodigo() {

			// Si existe, aumenta su cantidad.
			nuevaCantidad := item.GetCantidad() + cantidad

			return item.SetCantidad(nuevaCantidad)
		}
	}

	// Si no existe, crea un nuevo elemento.
	nuevoItem, err := NuevoItemCarrito(producto, cantidad)
	if err != nil {
		return err
	}

	// Agrega el nuevo elemento al carrito.
	c.items = append(c.items, nuevoItem)

	return nil
}

// MostrarCarrito muestra los productos seleccionados.
func (c *Carrito) MostrarCarrito() {

	// Comprueba si el carrito está vacío.
	if len(c.items) == 0 {
		fmt.Println("El carrito esta vacio.")
		return
	}

	fmt.Println("\n--- CARRITO DE COMPRAS ---")

	// Recorre los productos del carrito.
	for _, item := range c.items {
		fmt.Println("Producto:", item.GetProducto().GetNombre())
		fmt.Println("Codigo:", item.GetProducto().GetCodigo())
		fmt.Println("Precio:", item.GetProducto().GetPrecio())
		fmt.Println("Cantidad:", item.GetCantidad())
		fmt.Println("Subtotal:", item.CalcularSubtotal())
		fmt.Println("-------------------------")
	}
}

// CalcularTotal obtiene el valor total de la compra.
func (c *Carrito) CalcularTotal() float64 {

	// Variable para acumular los subtotales.
	var total float64

	// Recorre todos los elementos del carrito.
	for _, item := range c.items {
		total += item.CalcularSubtotal()
	}

	return total
}

// EliminarProducto retira un producto del carrito.
func (c *Carrito) EliminarProducto(codigo string) error {

	// Comprobamos que el carrito exista.
	if c == nil {
		return errors.New("el carrito no puede estar vacio")
	}

	// Creamos una nueva lista para conservar los productos.
	var nuevaLista []*ItemCarrito

	// Variable para comprobar si encontramos el producto.
	encontrado := false

	// Recorremos los elementos del carrito.
	for _, item := range c.items {

		if item != nil && item.GetProducto() != nil &&
			item.GetProducto().GetCodigo() == codigo {

			encontrado = true

		} else {
			// Conservamos los productos que no se eliminan.
			nuevaLista = append(nuevaLista, item)
		}
	}

	// Comprobamos si encontramos el producto.
	if !encontrado {
		return errors.New("producto no encontrado en el carrito")
	}

	// Actualizamos la lista del carrito.
	c.items = nuevaLista

	return nil
}

// ActualizarCantidadProducto modifica la cantidad de un producto.
func (c *Carrito) ActualizarCantidadProducto(codigo string, nuevaCantidad float64) error {

	// Recorremos los elementos del carrito.
	for _, item := range c.items {

		// Buscamos el producto mediante su código.
		if item.GetProducto().GetCodigo() == codigo {

			// Actualizamos la cantidad utilizando el setter.
			return item.SetCantidad(nuevaCantidad)
		}
	}

	// Devuelve un error si no encuentra el producto.
	return errors.New("producto no encontrado en el carrito")
}
