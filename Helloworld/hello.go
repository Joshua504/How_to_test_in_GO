package main

import "fmt"

const (
	spanish = "Spanish"
	french = "French"
	igbo = "Igbo"

	englishHelloPrefix = "Hello, "
	spanishHelloPrefix = "Hola, "
	frenchHelloPrefix = "Bonjour, "
	igboHelloPrefix = "Kedu, "
)

func Hello(n, l string) string{
	if n == ""{
		n = "chris"
	}

	return greetingPrefix(l) + n
}

func greetingPrefix(l string) (prefix string){
	switch l {
	case spanish:
		prefix = spanishHelloPrefix
	case french:
		prefix = frenchHelloPrefix
	case igbo:
		prefix = igboHelloPrefix
	default:
		prefix = englishHelloPrefix
	}
	return
}

func main() {
	fmt.Println(Hello("chris", ""))
	fmt.Println(Hello("bishop", "spanish"))
	fmt.Println(Hello("ebuka", "french"))
	fmt.Println(Hello("ebuka", "igbo"))
}