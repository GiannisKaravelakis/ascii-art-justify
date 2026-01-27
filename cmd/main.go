package main

import (
	"flag"
	"fmt"
	"os"

	"ascii-art-justify/internal"
)

func main() {
	var bannerFlag string
	var argument string

	for _, arg := range os.Args {
		if arg == "--align" || arg == "-align" {
			fmt.Println("Usage: go run ./cmd [OPTION] [STRING] [BANNER]\n\nExample: go run ./cmd --output=<fileName.txt> --align=right something standard")
			os.Exit(1)
		}
	}
	alignValue := flag.String("align", "", "set the alignment")

	// check if output flag has the correct format in argumemts
	for _, arg := range os.Args {
		if arg == "--output" || arg == "-output" {
			fmt.Println("Usage: go run . [OPTIONS] [STRING] [BANNER]\n\nEX: go run . --output=<fileName.txt> --align=right something standard")
			os.Exit(1)
		}
	}
	output_value := flag.String("output", "", "set the output file")

	flag.Parse()

	if (*alignValue != "right") && (*alignValue != "left") && (*alignValue != "center") && (*alignValue != "justify") && (*alignValue != "") {
		fmt.Println("Usage: go run ./cmd [OPTIONS] [STRING] [BANNER] \n\nExample: go run ./cmd --output=<fileName.txt> --align=right something standard")
		fmt.Println("The allowed values for [OPTION] are center, left, right or justify")
		os.Exit(2)
	}

	if len(flag.Args()) > 2 || len(flag.Args()) < 1 {
		fmt.Println("Usage: go run ./cmd [OPTIONS] [STRING] [BANNER] \n\nExample: go run ./cmd --output=<fileName.txt> --align=right something standard")
		os.Exit(3)
	} else if len(flag.Args()) == 2 {
		argument = flag.Args()[0]
		if flag.Args()[1] == "standard" {
			bannerFlag = "standard"
		} else if flag.Args()[1] == "shadow" {
			bannerFlag = "shadow"
		} else if flag.Args()[1] == "thinkertoy" {
			bannerFlag = "thinkertoy"
		} else {
			fmt.Println("Usage: go run ./cmd [OPTIONS] [STRING] [BANNER] \n\nExample: go run ./cmd --output=<fileName.txt> --align=right something standard")
			fmt.Println("\nThe allowed values for [BANNER] are standard, shadow or thinkertoy")
			os.Exit(4)
		}
	} else {
		bannerFlag = "standard"
		argument = flag.Args()[0]
	}

	for _, char := range argument {
		if char < ' ' || char > '~' {
			fmt.Println("The argument contained a character that cannot be represented! Valid characters are: ' !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~'.")
			os.Exit(3)
		}
	}

	asciiMap, err := internal.FileRead(bannerFlag)
	if err != nil {
		fmt.Printf("Error during dictionary creation: %v\n", err)
		os.Exit(1)
	}

	width, err := internal.TerminalWidth()
	if err != nil {
		width = 120 // fallback
	}

	output := internal.TransformAndAlign(argument, asciiMap, width, *alignValue)

	if *output_value != "" {
		if err := internal.WriteFile(*output_value, output); err != nil {
			fmt.Fprintln(os.Stderr, "write error:", err)
			os.Exit(6)
		}
	} else {
		fmt.Print(output)
	}
}
