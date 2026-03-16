package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 4 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]\nExample: go run . --align=right something standard")
		return
	}

	var inputText string
	bannerType := "standard"
	alignType := "left"

	if len(os.Args) == 2 {
		inputText = os.Args[1]
	} else if len(os.Args) == 3 {
		if strings.HasPrefix(os.Args[1], "--align=") {
			alignType = strings.TrimPrefix(os.Args[1], "--align=")
			inputText = os.Args[2]
		} else {
			inputText = os.Args[1]
			bannerType = os.Args[2]
		}
	} else {
		if strings.HasPrefix(os.Args[1], "--align=") {
			alignType = strings.TrimPrefix(os.Args[1], "--align=")
			inputText = os.Args[2]
			bannerType = os.Args[3]
		} else {
			fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]\nExample: go run . --align=right something standard")
			return
		}
	}

	if inputText == "" {
		return
	}

	termWidth := terminalWidth()
	art := AsciiArt(inputText, bannerType)

	artChar := strings.Split(art, "\n")
	asciiSize := len(artChar[0])

	var spacesNeeded int
	var spacePerGap int
	var extraSpace int

	if alignType != "right" && alignType != "center" && alignType != "justify" && alignType != "left" {
		fmt.Println("Error: Option should be center, right, justify or left")
		os.Exit(1)
	}

	switch alignType {
	case "right":
		spacesNeeded = termWidth - asciiSize
	case "center":
		spacesNeeded = (termWidth - asciiSize) / 2
	case "left":
		spacesNeeded = 0
	case "justify":
		rawWords := strings.Split(inputText, " ")
		words := []string{}
		for _, w := range rawWords {
			if w != "" {
				words = append(words, w)
			}
		}

		if len(words) == 0 {
			return
		}

		if len(words) == 1 {
			art := AsciiArt(words[0], bannerType)
			fmt.Print(art)
			return
		}

		totalWordWidth := 0
		for _, word := range words {
			art := AsciiArt(word, bannerType)
			rows := strings.Split(art, "\n")
			totalWordWidth += len(rows[0])
		}

		gaps := len(words) - 1
		totalSpaces := termWidth - totalWordWidth

		spacePerGap = totalSpaces / gaps
		extraSpace = totalSpaces % gaps

		for row := 0; row < 8; row++ {
			currentExtra := extraSpace
			for i, word := range words {
				art := AsciiArt(word, bannerType)
				rows := strings.Split(art, "\n")
				fmt.Print(rows[row])
				if i < gaps {
					fmt.Print(strings.Repeat(" ", spacePerGap))
					if currentExtra > 0 {
						fmt.Print(" ")
						currentExtra--
					}
				}
			}
			fmt.Println()
		}
		return
	}

	pad := strings.Repeat(" ", spacesNeeded)

	for _, line := range artChar {
		if line != "" {
			fmt.Print(pad, line, "\n")
		}
	}
}

func AsciiArt(inputText, bannerType string) string {
	if bannerType != "standard" && bannerType != "thinkertoy" && bannerType != "shadow" {
		fmt.Println("Error: Banner must be standard, shadow or thinkertoy")
		os.Exit(0)
	}
	bannerFile, err := os.ReadFile("banners/" + bannerType + ".txt")
	if err != nil {
		fmt.Println("Error: ", err)
		return ""
	}

	asciiChar := strings.Split(string(bannerFile), "\n")
	words := strings.Split(inputText, "\\n")
	result := ""

	if strings.ReplaceAll(inputText, "\\n", "") == "" {
		return strings.Repeat("\n", len(words)-1)
	}

	for _, word := range words {
		if word == "" {
			result += "\n"
			continue
		}

		for i := 0; i < 8; i++ {
			for _, char := range word {
				if char >= ' ' && char <= '~' {
					result += asciiChar[i+(int(char-' ')*9)+1]
				}
			}
			result += "\n"
		}
	}

	return result
}

func terminalWidth() int {
	cmd := exec.Command("tput", "cols")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		fmt.Print("error: ", err)
		return 0
	}
	cols := strings.TrimSpace(string(out))
	output, err := strconv.Atoi(cols)
	if err != nil {
		fmt.Print("error: ", err)
		return 0
	}
	return output
}
