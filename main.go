package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

const FileName string = "message.txt"

func main() {
	messageFile, err := os.Open(FileName)

	if err != nil {
		fmt.Println("file with name", FileName, " Not Found")
	}

	defer messageFile.Close()

	buf := make([]byte, 8)

	str := ""
	for {
		n, err := messageFile.Read(buf)

		if err != nil {
			if err == io.EOF {
				if str != "" {
					fmt.Println("read :", str)
				}
				log.Println("End of The File")
				return
			}
			log.Fatal("UnExcepted Error", err)
		}

		chaunks := string(buf[:n])
		parts := strings.Split(chaunks, "\n")

		str += parts[0]

		for i := 0; i < len(parts)-1; i++ {
			fmt.Printf("read: %s\n", str)
			str = "" // reset for next line
			if i+1 < len(parts)-1 {
				str = parts[i+1]
			}
		}

		str += parts[len(parts)-1]
	}

}
