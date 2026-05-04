package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {

	filePath := flag.String("file", "", "file path")
	flag.Parse()

	if *filePath == "" {
		fmt.Println("Please enter file path using --file")
		return
	}

	file, err := os.Open(*filePath)

	if err != nil {
		fmt.Println("Error opening file:", err)

	}

	defer file.Close()

	var total, errors, warings, infos int
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		total++

		lineUpper := strings.ToUpper(line)

		switch {
		case strings.Contains(lineUpper, "ERROR"):
			errors++
		case strings.Contains(lineUpper, "WARNING"):
			warings++
		case strings.Contains(lineUpper, "INFO"):
			infos++

		}

		if err := scanner.Err(); err != nil {
			fmt.Println("Error while reading file :", err)
			return
		}

	}
	fmt.Println("---------------Summary------------")
	fmt.Println("Total Lines:", total)
	fmt.Println("Errors:", errors)
	fmt.Println("Warnings:", warings)
	fmt.Println("TInfo:", infos)
}
