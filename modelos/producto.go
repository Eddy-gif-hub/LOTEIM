package modelos

import "errors"

// Producto representa un producto que comercializa LOTEIM.
// Sus atributos son privados para proteger la información.
type Producto struct {
	codigo    string
	nombre    string
	categoria string
	precio    float64
}

// NuevoProducto crea un producto con sus datos iniciales.
// El precio comienza en cero y se establece posteriormente.
func NuevoProducto(codigo, nombre, categoria string) *Producto {
	return &Producto{
		codigo:    codigo,
		nombre:    nombre,
		categoria: categoria,
	}
}

// SetPrecio permite modificar el precio del producto.
// Primero verifica que el precio sea mayor que cero.
// Si no es válido, devuelve un error.
func (p *Producto) SetPrecio(precio float64) error {

	if precio <= 0 {
		return errors.New("el precio debe ser mayor a cero")
	}

	// Actualiza el precio del producto original.
	p.precio = precio

	return nil
}

// GetPrecio permite consultar el precio actual del producto.
func (p *Producto) GetPrecio() float64 {
	return p.precio
}

// GetNombre permite consultar el nombre del producto.
func (p *Producto) GetNombre() string {
	return p.nombre
}

// SetNombre permite modificar el nombre del producto.
func (p *Producto) SetNombre(nombre string) error {

	if nombre == "" {
		return errors.New("el nombre no puede estar vacio")
	}

	p.nombre = nombre
	return nil
}

// GetCodigo permite consultar el codigo del producto.
func (p *Producto) GetCodigo() string {
	return p.codigo
}

// SetCodigo permite modificar el codigo del producto.
func (p *Producto) SetCodigo(codigo string) error {

	if codigo == "" {
		return errors.New("el codigo no puede estar vacio")
	}

	p.codigo = codigo
	return nil
}

// GetCategoria permite consultar la categoria del producto.
func (p *Producto) GetCategoria() string {
	return p.categoria
}

// SetCategoria permite modificar la categoria del producto.
func (p *Producto) SetCategoria(categoria string) error {

	if categoria == "" {
		return errors.New("la categoria no puede estar vacia")
	}

	p.categoria = categoria
	return nil
}
