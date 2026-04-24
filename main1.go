package main

import (
	"fmt"
)

type Producto struct {
	Nombre   string
	Precio   float64
	Cantidad int
}

func CalcularTotal(p Producto) float64 {

	return p.Precio * float64(p.Cantidad)
}

func MostrarEstadoStock(p Producto) {
	if p.Cantidad > 0 {
		fmt.Println("Estado: Disponible")
	} else {
		fmt.Println("Estado: Sin stock")
	}
}
func main() {

	prod1 := Producto{Nombre: "Laptop", Precio: 850.50, Cantidad: 5}
	prod2 := Producto{Nombre: "Mouse", Precio: 25.00, Cantidad: 0}
	prod3 := Producto{Nombre: "Teclado", Precio: 45.00, Cantidad: 12}

	listaProductos := []Producto{prod1, prod2, prod3}

	fmt.Println("==INVENTARIO==")

	for _, p := range listaProductos {

		fmt.Printf("\nProducto: %s\n", p.Nombre)
		fmt.Printf("Precio: $%.2f | Cantidad en caja: %d\n", p.Precio, p.Cantidad)

		total := CalcularTotal(p)
		fmt.Printf("Valor Total: $%.2f\n", total)

		MostrarEstadoStock(p)
	}
}
