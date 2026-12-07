package gestion_materiales

import (
	"errors"
	"fmt"
	"loteim/materiales"
)

// RegistrarMaterial agrega un material al inventario.
// Verifica que no exista otro material con el mismo código.
func RegistrarMaterial(lista []*materiales.Material, nuevo *materiales.Material) ([]*materiales.Material, error) {

	// Comprobamos que el nuevo material exista.
	if nuevo == nil {
		return lista, errors.New("el material no puede estar vacio")
	}

	// Recorremos los materiales registrados.
	for _, material := range lista {

		if material == nil {
			continue
		}

		// Comprueba si el código ya existe.
		if material.GetCodigo() == nuevo.GetCodigo() {
			return lista, errors.New("el codigo del material ya existe")
		}
	}

	// Agrega el nuevo material al inventario.
	lista = append(lista, nuevo)

	return lista, nil
}

// MostrarMateriales muestra todos los materiales del inventario.
func MostrarMateriales(lista []*materiales.Material) {

	if len(lista) == 0 {
		fmt.Println("No hay materiales registrados.")
		return
	}

	fmt.Println("\n--- INVENTARIO DE MATERIALES ---")

	for _, material := range lista {

		if material == nil {
			continue
		}

		fmt.Println("Codigo:", material.GetCodigo())
		fmt.Println("Nombre:", material.GetNombre())
		fmt.Println("Unidad:", material.GetUnidad())
		fmt.Println("Cantidad disponible:", material.GetCantidad())
		fmt.Println("--------------------------------")
	}
}

// BuscarMaterial busca un material mediante su código.
func BuscarMaterial(lista []*materiales.Material, codigo string) (*materiales.Material, error) {

	for _, material := range lista {

		if material == nil {
			continue
		}

		if material.GetCodigo() == codigo {
			return material, nil
		}
	}

	return nil, errors.New("material no encontrado")
}

// ActualizarCantidad modifica las existencias de un material.
func ActualizarCantidad(lista []*materiales.Material, codigo string, nuevaCantidad float64) error {

	// Busca el material mediante su código.
	material, err := BuscarMaterial(lista, codigo)
	if err != nil {
		return err
	}

	// Actualiza la cantidad utilizando el setter.
	err = material.SetCantidad(nuevaCantidad)
	if err != nil {
		return err
	}

	return nil
}

// EliminarMaterial retira un material del inventario.
func EliminarMaterial(lista []*materiales.Material, codigo string) ([]*materiales.Material, error) {

	nuevaLista := []*materiales.Material{}
	encontrado := false

	for _, material := range lista {

		if material != nil && material.GetCodigo() == codigo {
			encontrado = true
		} else {
			nuevaLista = append(nuevaLista, material)
		}
	}

	if !encontrado {
		return lista, errors.New("material no encontrado")
	}

	return nuevaLista, nil
}
