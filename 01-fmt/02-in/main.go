package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Função para limpar a tela do terminal de forma portátil.
func clearScreen() {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		// No Windows, usa "cmd /c cls"
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		// No Linux, macOS, etc., usa "clear"
		cmd = exec.Command("clear")
	}

	cmd.Stdout = os.Stdout
	cmd.Run()
}

func clearScreenANSI() {
	// Escreve a sequência de escape ANSI diretamente para Stdout
	// \x1b é o caractere de escape (ESC)
	// [2J limpa a tela inteira
	// [H move o cursor para a posição home (superior esquerdo)
	// Também é possível usar "\x1b[3J" para limpar o buffer de scrollback em alguns terminais
	fmt.Fprint(os.Stdout, "\x1b[2J\x1b[H")
}

func main() {

	fmt.Println("=======================================")
	fmt.Println("Método 1: fmt.Scan (Lê um único Token)")
	fmt.Println("=======================================")

	// --- 1. fmt.Scan: Lê o PRÓXIMO token (palavra ou número) até encontrar um espaço ou quebra de linha. ---
	// Se houver mais dados na linha (ex: "Maria Silva"), ele armazena "Maria" e deixa " Silva" para a próxima leitura.
	var primeiroNome string
	var idade int

	fmt.Print("O Scan ignora o Enter. Digite seu primeiro nome [ENTER] idade (ex: João 25): ")

	// Tenta ler o primeiro token (string) e o segundo token (int)
	n, err := fmt.Scan(&primeiroNome, &idade)

	if err != nil && n > 0 {
		fmt.Printf("⚠️ Erro de leitura em Scan: %v\n", err)
	} else if n == 2 {
		fmt.Printf("✅ Scan leu: Nome: %s, Idade: %d\n", primeiroNome, idade)
	} else {
		// Se a leitura falhou parcialmente (ex: digitou apenas o nome)
		fmt.Printf("❌ Scan falhou ao ler todos os 2 valores esperados.\n")
	}

	// -------------------------------------------------------------
	// Limpando o buffer de entrada (para remover dados não lidos de Scan)
	var lixo string
	fmt.Scanln(&lixo)
	clearScreen()

	fmt.Println("\n=======================================")
	fmt.Println("Método 2: fmt.Scanln (Lê Tokens separado por ESPAÇO, MAS exige Enter)")
	fmt.Println("=======================================")

	// --- 2. fmt.Scanln: Lê tokens (palavras ou números) até encontrar uma quebra de linha (Enter). ---
	// Ele exige que a leitura termine exatamente na quebra de linha.
	var cidade string
	var numeroCasa int

	fmt.Print("O Scanln exige Enter. Digite sua cidade (uma palavra) e número da casa (ex: Cidade 123): ")

	// Tenta ler dois tokens e espera que o usuário aperte Enter logo após o segundo.
	n, err = fmt.Scanln(&cidade, &numeroCasa)

	if err != nil && n > 0 {
		fmt.Printf("⚠️ Erro de leitura em Scanln (pode ser excesso de tokens): %v\n", err)
	} else if n == 2 {
		fmt.Printf("✅ Scanln leu: Cidade: %s, Número: %d\n", cidade, numeroCasa)
	} else {
		fmt.Printf("❌ Scanln falhou ao ler todos os 2 valores esperados.\n")
	}

	// Limpar buffer (o último enter do Scan anterior ainda pode estar lá)
	// Mas como o Scan ignora espaços, ele consumiria o enter se fosse chamado de novo.
	// Porém, o Scanln NÃO ignora. Então precisamos limpar.
	// Uma forma bruta de limpar até o fim da linha:
	fmt.Scanln(&lixo)

	clearScreenANSI()

	fmt.Println("\n=======================================")
	fmt.Println("Método 3: bufio.NewReader (Lê a LINHA INTEIRA)")
	fmt.Println("=======================================")

	// --- 3. bufio.NewReader().ReadString('\n'): Lê todos os caracteres, incluindo espaços, até a quebra de linha. ---
	// Este é o método padrão para ler frases ou nomes compostos.
	fmt.Print("Digite sua frase ou nome completo (com espaços): ")

	// Variável de leitura do sistema operacional para bufio
	reader := bufio.NewReader(os.Stdin)

	// Tenta ler todos os caracteres até encontrar '\n' (a tecla Enter)
	linha, err := reader.ReadString('\n')

	if err != nil {
		fmt.Printf("⚠️ Erro de leitura em bufio: %v\n", err)
	}

	// Remove a quebra de linha no final para limpar o resultado
	fraseCompleta := strings.TrimSpace(linha)

	fmt.Printf("✅ bufio leu: '%s'\n", fraseCompleta)
}
