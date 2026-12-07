package ventas

import (
	"errors"
	"fmt"
	"loteim/pedidos"
)

// Venta representa una venta realizada a partir de un pedido.
type Venta struct {
	codigo string
	pedido *pedidos.Pedido
	total  float64
	estado string
}

// NuevaVenta crea una venta a partir de un pedido.
func NuevaVenta(codigo string, pedido *pedidos.Pedido) (*Venta, error) {

	// Validamos el codigo de la venta.
	if codigo == "" {
		return nil, errors.New("el codigo de la venta no puede estar vacio")
	}

	// Comprobamos que exista un pedido.
	if pedido == nil {
		return nil, errors.New("el pedido no puede estar vacio")
	}

	// Comprobamos que el pedido tenga un total valido.
	if pedido.GetTotal() <= 0 {
		return nil, errors.New("el pedido debe tener un total mayor a cero")
	}

	// Creamos la venta.
	return &Venta{
		codigo: codigo,
		pedido: pedido,
		total:  pedido.GetTotal(),
		estado: "Registrada",
	}, nil
}

// GetCodigo devuelve el codigo de la venta.
func (v *Venta) GetCodigo() string {
	return v.codigo
}

// GetPedido devuelve el pedido asociado a la venta.
func (v *Venta) GetPedido() *pedidos.Pedido {
	return v.pedido
}

// GetTotal devuelve el total de la venta.
func (v *Venta) GetTotal() float64 {
	return v.total
}

// GetEstado devuelve el estado de la venta.
func (v *Venta) GetEstado() string {
	return v.estado
}

// SetEstado modifica el estado de la venta.
func (v *Venta) SetEstado(estado string) error {
	if estado == "" {
		return errors.New("el estado no puede estar vacio")
	}

	v.estado = estado
	return nil
}

// SetTotal modifica el total de la venta.
func (v *Venta) SetTotal(total float64) error {
	if total <= 0 {
		return errors.New("el total debe ser mayor a cero")
	}

	v.total = total
	return nil
}

// VentaOperaciones define las operaciones principales de una venta.
type VentaOperaciones interface {
	GetCodigo() string
	GetTotal() float64
	GetEstado() string
	SetEstado(estado string) error
}

// Verifica que Venta cumple con la interfaz VentaOperaciones.
var _ VentaOperaciones = (*Venta)(nil)

// MostrarResumenVenta muestra la información de una venta usando una interfaz.
func MostrarResumenVenta(v VentaOperaciones) {
	fmt.Println("\n--- RESUMEN DE LA VENTA ---")
	fmt.Println("Codigo:", v.GetCodigo())
	fmt.Println("Total:", v.GetTotal())
	fmt.Println("Estado:", v.GetEstado())
}

// RegistrarVenta agrega una venta al listado si su codigo no esta repetido.
func RegistrarVenta(lista []*Venta, nueva *Venta) ([]*Venta, error) {
	if nueva == nil {
		return lista, errors.New("la venta no puede estar vacia")
	}

	for _, venta := range lista {
		if venta.GetCodigo() == nueva.GetCodigo() {
			return lista, errors.New("ya existe una venta con ese codigo")
		}
	}

	lista = append(lista, nueva)
	return lista, nil
}

// MostrarVentas muestra todas las ventas registradas.
func MostrarVentas(lista []*Venta) {
	if len(lista) == 0 {
		fmt.Println("No existen ventas registradas.")
		return
	}

	for _, venta := range lista {
		fmt.Println("\n--- INFORMACION DE LA VENTA ---")
		fmt.Println("Codigo:", venta.GetCodigo())
		fmt.Println("Codigo del pedido:", venta.GetPedido().GetCodigo())
		fmt.Println("Total:", venta.GetTotal())
		fmt.Println("Estado:", venta.GetEstado())
	}
}

// BuscarVenta busca una venta mediante su codigo.
func BuscarVenta(lista []*Venta, codigo string) (*Venta, error) {
	for _, venta := range lista {
		if venta.GetCodigo() == codigo {
			return venta, nil
		}
	}

	return nil, errors.New("venta no encontrada")
}

// ActualizarEstadoVenta modifica el estado de una venta.
func ActualizarEstadoVenta(lista []*Venta, codigo string, nuevoEstado string) error {
	venta, err := BuscarVenta(lista, codigo)
	if err != nil {
		return err
	}

	return venta.SetEstado(nuevoEstado)
}

// EliminarVenta elimina una venta mediante su codigo.
func EliminarVenta(lista []*Venta, codigo string) ([]*Venta, error) {
	nuevaLista := []*Venta{}
	encontrado := false

	for _, venta := range lista {
		if venta.GetCodigo() == codigo {
			encontrado = true
		} else {
			nuevaLista = append(nuevaLista, venta)
		}
	}

	if !encontrado {
		return lista, errors.New("venta no encontrada")
	}

	return nuevaLista, nil
}
