package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	var bannerFlag string
	var argument string

	for _, arg := range os.Args {
		if arg == "--align" || arg == "-align" {
			fmt.Println("Usage: go run ./cmd [OPTION] [STRING] [BANNER]\n\nExample: go run ./cmd --align=right something standard")
			os.Exit(1)
		}
	}

	alignValue := flag.String("align", "", "set the alignment")

	flag.Parse()

	fmt.Println(flag.Args())
	fmt.Println(*alignValue)

	if (*alignValue != "right") && (*alignValue != "left") && (*alignValue != "center") && (*alignValue != "justify") && (*alignValue != "") {
		fmt.Println("Usage: go run ./cmd [OPTION] [STRING] [BANNER] \n\nExample: go run ./cmd --align=right something standard")
		fmt.Println("The allowed values for [OPTION] are center, left, right or justify")
		os.Exit(2)
	}

	if len(flag.Args()) > 2 || len(flag.Args()) < 1 {
		fmt.Println("Usage: go run ./cmd [OPTION] [STRING] [BANNER] \n\nExample: go run ./cmd --align=right something standard")
		os.Exit(3)
	} else if len(flag.Args()) == 2 {
		if flag.Args()[1] == "standard" {
			bannerFlag = "standard"
			argument = flag.Args()[0]
		} else if flag.Args()[1] == "shadow" {
			bannerFlag = "shadow"
			argument = flag.Args()[0]
		} else if flag.Args()[1] == "thinkertoy" {
			bannerFlag = "thinkertoy"
			argument = flag.Args()[0]
		} else {
			fmt.Println("Usage: go run ./cmd [OPTION] [STRING] [BANNER] \n\nExample: go run ./cmd --align=right something standard")
			fmt.Println("\nThe allowed values for [BANNER] are standard, shadow or thinkertoy")
			os.Exit(4)
		}
	} else {
		bannerFlag = "standard"
		argument = flag.Args()[0]
	}

	fmt.Println(bannerFlag)
	fmt.Println(argument)
}
