package main

import (
	"fmt"
	"io"
	"os"
)

const FileName string = "message.txt"

func main() {
	messageFile, err := os.Open(FileName)

	if err != nil {
		fmt.Println("file with name", FileName, " Not Found")
	}

	defer messageFile.Close()

	Readbuffer := make([]byte, 8)

	for {
		current, err := messageFile.Read(Readbuffer)

		if current == 0 {
			break
		} else if err != nil {
			if err == io.EOF {
				fmt.Println("End of the file")
			} else {
				fmt.Println("File Read Error", err)
			}
			break
		} else {
			fmt.Printf("read %s\n", string(Readbuffer[:current]))
		}
	}

	fmt.Println("File Read Done")

}
