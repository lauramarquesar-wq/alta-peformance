package main

import "fmt"

/*
1. Deve-se à falta de escalabilidade. A escalabilidade assegura que, à medida que o sistema cresce em número de tráfego, volume de dados e sobrecarga, existam maneiras coerentes de lidar com isso. O caso 1 nos mostra a falha diante desse pilar, já que, sob carga de tráfego, o tempo de espera passou de 2 segundos para 45 segundos, o que causou desistência.

2. Deve-se à falta de confiabilidade. A confiabilidade assegura que o sistema continue funcionando no mesmo nível de desempenho, mesmo diante de falhas de hardware ou software. No caso citado, um erro de concorrência no código expôs os dados de pagamento de um cliente para outro que estava navegando simultaneamente.

3. Deve-se à falta de manutenibilidade. A manutenibilidade assegura que, com o tempo, muitas pessoas diferentes irão trabalhar no mesmo sistema e que todas devem ser capazes de atuar nele de forma produtiva. No caso três, a equipe tentou corrigir um bug urgente, mas, devido à falta de documentação atualizada e à complexidade do sistema, a alteração levaria dias para ser homologada e testada.
*/
func main() {
	fmt.Println("Ambiente configurado por: Laura Marques")
	fmt.Println("Partiu carnaval, mas com o mindset de Alta peformance!")
}
