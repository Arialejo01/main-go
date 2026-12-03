package main

import "fmt"

// 1. Encuentra el número más grande en la lista
func calcularMaximo(numeros []int, canal chan int) {
	maximo := numeros[0]
	for _, num := range numeros {
		if num > maximo {
			maximo = num
		}
	}
	canal <- maximo // Envía el resultado al canal
}

// 2. Calcula el producto de todos los elementos
func calcularProducto(numeros []int, canal chan int) {
	producto := 1
	for _, num := range numeros {
		producto *= num
	}
	canal <- producto // Envía el resultado al canal
}

// 3. Cuenta cuántos números pares hay en la lista
func contarPares(numeros []int, canal chan int) {
	pares := 0
	for _, num := range numeros {
		if num%2 == 0 {
			pares++
		}
	}
	canal <- pares // Envía el resultado al canal
}

func main() {
	// Lista de números de entrada
	numeros := []int{2, 5, 8, 3, 4}

	// Creamos un canal para recibir el resultado de cada tarea
	canalMaximo := make(chan int)
	canalProducto := make(chan int)
	canalPares := make(chan int)

	// Ejecutamos las tres funciones en paralelo usando goroutines
	go calcularMaximo(numeros, canalMaximo)
	go calcularProducto(numeros, canalProducto)
	go calcularPares(numeros, canalPares)

	// Recibimos los resultados desde los canales (el programa espera aquí hasta que terminen)
	resMaximo := <-canalMaximo
	resProducto := <-canalProducto
	resPares := <-canalPares

	// Mostramos los resultados
	fmt.Println("Lista de números:", numeros)
	fmt.Println("El número máximo es:", resMaximo)
	fmt.Println("El producto de los elementos es:", resProducto)
	fmt.Println("Cantidad de números pares:", resPares)
