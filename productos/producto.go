package productos

import (
	"errors"
	"fmt"
	"loteim/modelos"
)

// RegistrarProducto agrega un producto al catalogo.
// Antes de registrarlo, comprueba que su codigo no exista.

// RegistrarProducto agrega un producto al catalogo.
// Antes de registrarlo, comprueba que su codigo no exista.
func RegistrarProducto(lista []*modelos.Producto, nuevo *modelos.Producto) ([]*modelos.Producto, error) {

	// Comprobamos que el nuevo producto exista.
	if nuevo == nil {
		return lista, errors.New("el producto no puede estar vacio")
	}

	// Recorremos los productos que ya estan registrados.
	for _, producto := range lista {

		// Comprobamos que el producto existente no sea nulo.
		if producto == nil {
			continue
		}

		// Comparamos el codigo del producto existente con el nuevo.
		if producto.GetCodigo() == nuevo.GetCodigo() {
			return lista, errors.New("el codigo del producto ya existe")
		}
	}

	// Si el codigo no esta repetido, agregamos el nuevo producto.
	lista = append(lista, nuevo)

	// Devolvemos la lista actualizada y sin errores.
	return lista, nil
}

// MostrarProductos muestra todos los productos del catalogo.
func MostrarProductos(lista []*modelos.Producto) {

	// Comprobamos si el catalogo esta vacio.
	if len(lista) == 0 {
		fmt.Println("No hay productos registrados.")
		return
	}

	// Mostramos el titulo del catalogo.
	fmt.Println("\n===== CATALOGO DE PRODUCTOS =====")

	// Recorremos todos los productos registrados.
	for _, producto := range lista {

		// Mostramos los datos utilizando los getters.
		fmt.Println("Codigo:", producto.GetCodigo())
		fmt.Println("Nombre:", producto.GetNombre())
		fmt.Println("Categoria:", producto.GetCategoria())
		fmt.Println("Precio:", producto.GetPrecio())
		fmt.Println("--------------------------------")
	}
}

// BuscarProducto busca un producto utilizando su codigo.
func BuscarProducto(lista []*modelos.Producto, codigo string) (*modelos.Producto, error) {

	// Recorremos todos los productos del catalogo.
	for _, producto := range lista {

		// Comparamos el codigo del producto con el codigo buscado.
		if producto.GetCodigo() == codigo {

			// Si encontramos coincidencia, devolvemos el producto.
			return producto, nil
		}
	}

	// Si no encontramos el producto, devolvemos un error.
	return nil, errors.New("producto no encontrado")
}

// ActualizarPrecio modifica el precio de un producto.
// Primero busca el producto mediante su codigo.

func ActualizarPrecio(lista []*modelos.Producto, codigo string, nuevoPrecio float64) error {
	// Buscamos el producto utilizando su codigo.
	producto, err := BuscarProducto(lista, codigo)

	// Comprobamos si el producto existe.
	if err != nil {
		return err
	}
	// Modificamos el precio utilizando el setter.
	err = producto.SetPrecio(nuevoPrecio)

	// Comprobamos si el nuevo precio es valido.
	if err != nil {
		return err
	}

	// Confirmamos que el precio fue actualizado.
	return nil
}

// EliminarProducto elimina un producto utilizando su codigo.
func EliminarProducto(lista []*modelos.Producto, codigo string) ([]*modelos.Producto, error) {
	// Creamos una nueva lista para almacenar los productos.
	var nuevaLista []*modelos.Producto

	// Recorremos los productos del catalogo.
	for _, producto := range lista {

		// Comprobamos si el codigo es diferente al que queremos eliminar.
		if producto.GetCodigo() != codigo {

			// Conservamos los productos que no queremos eliminar.
			nuevaLista = append(nuevaLista, producto)
		}
	}
	// Comprobamos si ningun producto fue eliminado.
	if len(nuevaLista) == len(lista) {
		return lista, errors.New("producto no encontrado")
	}

	// Devolvemos la nueva lista sin el producto eliminado.
	return nuevaLista, nil
}
