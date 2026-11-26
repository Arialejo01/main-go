package main

import (
	"fmt"
)

type InformacionProducto interface {
	MostrarInfo() string
}

type ProductoBase struct {
	ID       int
	Nombre   string
	Precio   float64
	Cantidad int
}

type Electronico struct {
	ProductoBase
	GarantiaMeses int
}

type Alimento struct {
	ProductoBase
	FechaExpiracion string
}

type Inventario struct {
	Productos []InformacionProducto
}

func (p ProductoBase) MostrarInfo() string {
	return fmt.Sprintf("ID: %d, Nombre: %s, Precio: %.2f, Cantidad: %d", p.ID, p.Nombre, p.Precio, p.Cantidad)
}

func (e Electronico) MostrarInfo() string {
	return e.ProductoBase.MostrarInfo() + fmt.Sprintf(", Garantia: %d meses", e.GarantiaMeses)
}

func (a Alimento) MostrarInfo() string {
	return a.ProductoBase.MostrarInfo() + ", Expira: " + a.FechaExpiracion
}

func NuevoProductoElectronico(id int, nombre string, precio float64, cantidad int, garantia int) Electronico {
	return Electronico{
		ProductoBase:  ProductoBase{id, nombre, precio, cantidad},
		GarantiaMeses: garantia,
	}
}

func NuevoProductoAlimento(id int, nombre string, precio float64, cantidad int, fechaExp string) Alimento {
	return Alimento{
		ProductoBase:    ProductoBase{id, nombre, precio, cantidad},
		FechaExpiracion: fechaExp,
	}
}

func (inv *Inventario) AgregarProducto(p InformacionProducto) {
	inv.Productos = append(inv.Productos, p)
}

func (inv *Inventario) ListarProductos() {
	for _, p := range inv.Productos {
		fmt.Println(p.MostrarInfo())
	}
}

func main() {
	inv := Inventario{}

	laptop := NuevoProductoElectronico(1, "Laptop", 850.50, 5, 12)
	leche := NuevoProductoAlimento(2, "Leche", 1.10, 40, "2026-12-15")

	inv.AgregarProducto(laptop)
	inv.AgregarProducto(leche)

	inv.ListarProductos()
}