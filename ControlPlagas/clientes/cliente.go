// Package clientes gestiona los clientes de la empresa de control de plagas:
// residenciales, comerciales e industriales.
//
// Encapsulación: los campos del struct Cliente son privados (empiezan con
// minúscula), así que otro paquete no puede cambiarlos directamente. Solo se
// leen con los getters (Nombre, RUC…) y se cambian con los setters
// (SetTelefono, SetDireccion…), que validan el dato antes de guardarlo.
package clientes

import (
	"encoding/json"
	"fmt"
	"strings"

	"controlplagas/errores"
	"controlplagas/validar"
)

// Tipo de cliente.
type Tipo string

// Tipos de cliente que acepta el sistema.
const (
	Residencial Tipo = "residencial"
	Comercial   Tipo = "comercial"
	Industrial  Tipo = "industrial"
)

// ParseTipo convierte el texto que escribe el usuario en un Tipo válido.
func ParseTipo(texto string) (Tipo, error) {
	t := Tipo(strings.ToLower(strings.TrimSpace(texto)))
	switch t {
	case Residencial, Comercial, Industrial:
		return t, nil
	}
	return "", errores.Validacion("tipo", fmt.Sprintf("%q no es válido (use residencial, comercial o industrial)", texto))
}

// Cliente es un cliente de la empresa. Sus campos son privados.
type Cliente struct {
	id        int
	nombre    string
	ruc       string
	telefono  string
	direccion string
	tipo      Tipo
}

// Datos son los datos que se piden para registrar un cliente.
// Es el formato JSON que recibe el servicio web POST /api/clientes.
type Datos struct {
	Nombre    string `json:"nombre"`
	RUC       string `json:"ruc"`
	Telefono  string `json:"telefono"`
	Direccion string `json:"direccion"`
	Tipo      string `json:"tipo"`
}

// NuevoCliente es el constructor: valida todos los datos y devuelve el
// cliente listo para registrarse. El ID lo asigna el repositorio.
func NuevoCliente(d Datos) (*Cliente, error) {
	c := &Cliente{}
	ruc, err := validar.Digitos("RUC", d.RUC, 13)
	if err != nil {
		return nil, err
	}
	c.ruc = ruc // el RUC no tiene setter: no cambia después del registro

	// Los setters validan cada dato; si uno falla, no se crea el cliente.
	if err := c.SetNombre(d.Nombre); err != nil {
		return nil, err
	}
	if err := c.SetTelefono(d.Telefono); err != nil {
		return nil, err
	}
	if err := c.SetDireccion(d.Direccion); err != nil {
		return nil, err
	}
	if err := c.SetTipo(d.Tipo); err != nil {
		return nil, err
	}
	return c, nil
}

// ---------- Getters ----------

func (c Cliente) ID() int           { return c.id }
func (c Cliente) Nombre() string    { return c.nombre }
func (c Cliente) RUC() string       { return c.ruc }
func (c Cliente) Telefono() string  { return c.telefono }
func (c Cliente) Direccion() string { return c.direccion }
func (c Cliente) Tipo() Tipo        { return c.tipo }

// ---------- Setters (validan antes de cambiar) ----------

// SetNombre cambia el nombre o razón social.
func (c *Cliente) SetNombre(nombre string) error {
	n, err := validar.Obligatorio("nombre", nombre)
	if err != nil {
		return err
	}
	c.nombre = n
	return nil
}

// SetTelefono cambia el teléfono de contacto (9 o 10 dígitos).
func (c *Cliente) SetTelefono(telefono string) error {
	t, err := validar.Telefono(telefono)
	if err != nil {
		return err
	}
	c.telefono = t
	return nil
}

// SetDireccion cambia la dirección del cliente.
func (c *Cliente) SetDireccion(direccion string) error {
	d, err := validar.Obligatorio("dirección", direccion)
	if err != nil {
		return err
	}
	c.direccion = d
	return nil
}

// SetTipo cambia el tipo de cliente.
func (c *Cliente) SetTipo(tipo string) error {
	t, err := ParseTipo(tipo)
	if err != nil {
		return err
	}
	c.tipo = t
	return nil
}

// String cumple la interfaz fmt.Stringer: así el menú imprime cualquier
// entidad del sistema de la misma forma (polimorfismo).
func (c Cliente) String() string {
	return fmt.Sprintf("#%d %s | RUC %s | %s | tel. %s | %s",
		c.id, c.nombre, c.ruc, c.tipo, c.telefono, c.direccion)
}

// clienteJSON es la forma pública del cliente al serializarlo.
type clienteJSON struct {
	ID        int    `json:"id"`
	Nombre    string `json:"nombre"`
	RUC       string `json:"ruc"`
	Telefono  string `json:"telefono"`
	Direccion string `json:"direccion"`
	Tipo      Tipo   `json:"tipo"`
}

// MarshalJSON cumple la interfaz json.Marshaler. Como los campos son
// privados, encoding/json no los vería; este método decide qué se publica.
func (c Cliente) MarshalJSON() ([]byte, error) {
	return json.Marshal(clienteJSON{
		ID: c.id, Nombre: c.nombre, RUC: c.ruc,
		Telefono: c.telefono, Direccion: c.direccion, Tipo: c.tipo,
	})
}
