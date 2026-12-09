package input

import (
	"flag"
	"log"
	"os"
)

func ReadInput() (string, error) {
	inputPath := flag.String("input", "", "path to input file")
	flag.Parse()

	if *inputPath == "" {
		log.Fatal("specify an input file with -input")
	}

	data, err := os.ReadFile(*inputPath)
	if err != nil {
		log.Fatal(err)
	}
	return string(data), nil
}
