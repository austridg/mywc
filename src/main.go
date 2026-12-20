package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

type FileInfo struct {
	chars int
	lines int
	bytes int
	name  string
}

type FlagArgs struct {
	showBytes bool
}

func getFileBytes(filename string) int {
	file, err := os.Open(filename)
	if err != nil {

		fmt.Println("mywc:", err)
		return 0
	}

	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		fmt.Println("mywc:", err)
		return 0
	}

	return len(data)

}

func main() {
	var flagArgs FlagArgs

	flag.BoolVar(&flagArgs.showBytes, "c", false, "Chars")

	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Println("No file specified")
		return
	}

	files := flag.Args()

	var totalBytes int

	for i := 0; i < flag.NArg(); i++ {

		if flagArgs.showBytes {
			bytes := getFileBytes(files[i])
			if bytes <= 0 {
				continue
			}
			fmt.Printf("\t%d", bytes)
			totalBytes += bytes
		}

		fmt.Printf("\t%s\n", files[i])

	}

	if flag.NArg() > 1 && flagArgs.showBytes {
		fmt.Printf("\t%d\t%s\n", totalBytes, "Total")
	}

}
