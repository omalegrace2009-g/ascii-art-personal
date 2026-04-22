package main

import (
	"fmt"
	"os"
	"strings"
)

func ReadBanner(file string) ([]string, error) {
	banner, err := os.ReadFile(file)

	if err != nil {
		return nil, err
	}

	line := strings.Split(string(banner), "\n")
	return line, nil
}

func GetPosition(banner []string, bin rune) []string {
	start := (int(bin) - 32) * 9
	if bin < 32 || bin > 126 {
		return nil
	}
	return banner[start+1 : start+9]
}

func PrintArt(banner []string, print []string) {
	for _, git := range print {
		if git == "" {
			fmt.Println()
			continue
		}
		for i := 0; i <= 7; i++ {
			for _, lit := range git {
				charArt := GetPosition(banner, lit)
				if charArt == nil {
					continue
				}
				fmt.Print(charArt[i])
			}
			fmt.Println()
		}
	}
}

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Println("Usage: go run . [string]")
		return
	}
	input := os.Args[1]
	
	lines := strings.Split(input, "\\n")
	if lines[0] == "" {
		lines = lines[1:]
	}
	ban, err := ReadBanner("banner/standard.txt")
	if err != nil {
		fmt.Println("Error reading file :", err)
		return
	}
	if len(os.Args) == 3 {
		still := os.Args[2] + ".txt"
		art, err := ReadBanner(still)
		if err != nil {
			fmt.Println("Error: ", err)
			return
		}
		PrintArt(art, lines)
	} else {
		PrintArt(ban, lines)
	}
	fmt.Println(len(os.Args))
}
