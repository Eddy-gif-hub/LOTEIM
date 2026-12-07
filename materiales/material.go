package materiales

import "errors"

// Material representa un material utilizado por LOTEIM.
type Material struct {
	// Atributos privados para proteger la información.
	codigo   string
	nombre   string
	unidad   string
	cantidad float64
}

// NuevoMaterial crea un material con sus datos iniciales.

// NuevoMaterial crea un material con sus datos iniciales.
func NuevoMaterial(codigo, nombre, unidad string, cantidad float64) (*Material, error) {

	if codigo == "" {
		return nil, errors.New("el codigo no puede estar vacio")
	}

	if nombre == "" {
		return nil, errors.New("el nombre no puede estar vacio")
	}

	if unidad == "" {
		return nil, errors.New("la unidad no puede estar vacia")
	}

	if cantidad < 0 {
		return nil, errors.New("la cantidad no puede ser negativa")
	}

	return &Material{
		codigo:   codigo,
		nombre:   nombre,
		unidad:   unidad,
		cantidad: cantidad,
	}, nil
}

// GetCodigo permite consultar el código del material.
func (m *Material) GetCodigo() string {
	return m.codigo
}

// SetCodigo permite modificar el código del material.
func (m *Material) SetCodigo(codigo string) error {
	if codigo == "" {
		return errors.New("el codigo no puede estar vacio")
	}

	m.codigo = codigo
	return nil
}

// GetNombre permite consultar el nombre del material.
func (m *Material) GetNombre() string {
	return m.nombre
}

// SetNombre permite modificar el nombre del material.
func (m *Material) SetNombre(nombre string) error {
	if nombre == "" {
		return errors.New("el nombre no puede estar vacio")
	}

	m.nombre = nombre
	return nil
}

// GetUnidad permite consultar la unidad del material.
func (m *Material) GetUnidad() string {
	return m.unidad
}

// SetUnidad permite modificar la unidad del material.
func (m *Material) SetUnidad(unidad string) error {
	if unidad == "" {
		return errors.New("la unidad no puede estar vacia")
	}

	m.unidad = unidad
	return nil
}

// GetCantidad permite consultar la cantidad disponible.
func (m *Material) GetCantidad() float64 {
	return m.cantidad
}

// SetCantidad permite actualizar la cantidad disponible.
func (m *Material) SetCantidad(cantidad float64) error {
	if cantidad < 0 {
		return errors.New("la cantidad no puede ser negativa")
	}

	m.cantidad = cantidad
	return nil
}
