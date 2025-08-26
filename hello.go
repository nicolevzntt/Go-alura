package main

import (
	"fmt"
	"reflect"
)

func main() {
	nome:= "nicole"
	versao := 1.1


	fmt.Println("Olá Srta", nome)
	fmt.Println("o tipo da variavel versão é", reflect.TypeOf(versao))
	fmt.Println("Esse programa esta na versão:", versao)

	fmt.Println("1-Iniciar monitoramento")
	fmt.Println("2- Exibir logs")
	fmt.Println("0-Sair do programa")

	var comando int
	fmt.Scanf("%d", &comando) /* // Scanf precisa saber onde armazenar o valor digitado. Então você passa o endereço de memória (&comando) ou referencia. Assim, o ScanF escreve diretamente dentro da variável comando. */

	// ou

	/* var comando int
	fmt.Scan(comando) - infere o tipo pelo argumento*/

	fmt.Println("O endereço da minha variavel comando é", &comando)
	fmt.Println("O comando escolhido foi:", comando)

}
