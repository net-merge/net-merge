package main

import (
	"fmt"
	"net-merge/internal/i18n"
	"os"
	"strings"
)

func main() {
	fmt.Println("LANG:", os.Getenv("LANG"))
	fmt.Println("LC_ALL:", os.Getenv("LC_ALL"))
	fmt.Println("Detect():", i18n.Detect())
	fmt.Println("Parse(ja_JP.UTF-8):", i18n.Parse("ja_JP.UTF-8"))
	fmt.Println("Parse(ja):", i18n.Parse("ja"))
	i18n.Init("")
	fmt.Println("Current after Init(''):", i18n.Current())
	fmt.Println("StateMerging:", i18n.S().StateMerging)
	first := strings.Split(i18n.S().CLI.Usage, "\n")[0]
	fmt.Println("CLI.Usage first:", first)
}
