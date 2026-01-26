package main

import (
	"flag"
	"fmt"
	"os"
	"syscall"
	"unsafe"

	"ascii-art-justify/internal"
)

type winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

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

	if (*alignValue != "right") && (*alignValue != "left") && (*alignValue != "center") && (*alignValue != "justify") && (*alignValue != "") {
		fmt.Println("Usage: go run ./cmd [OPTION] [STRING] [BANNER] \n\nExample: go run ./cmd --align=right something standard")
		fmt.Println("The allowed values for [OPTION] are center, left, right or justify")
		os.Exit(2)
	}

	if len(flag.Args()) > 2 || len(flag.Args()) < 1 {
		fmt.Println("Usage: go run ./cmd [OPTION] [STRING] [BANNER] \n\nExample: go run ./cmd --align=right something standard")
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
			fmt.Println("Usage: go run ./cmd [OPTION] [STRING] [BANNER] \n\nExample: go run ./cmd --align=right something standard")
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

	width, err := TerminalWidth()
	if err != nil {
		width = 380 // fallback
	}
	fmt.Println(width)

	output := internal.TransformAndAlign(argument, asciiMap, width, *alignValue)

	fmt.Print(output)
}

func TerminalWidth() (int, error) {
	ws := &winsize{}
	fd := os.Stdout.Fd()
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		fd,
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(ws)),
	)
	if errno != 0 {
		return 0, errno
	}
	return int(ws.Col), nil
}
