package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	dataStream := make(chan string)

	go func() {
		defer f.Close()
		defer close(dataStream)

		buf := make([]byte, 8)
		str := ""
		for {
			n, err := f.Read(buf)
			if err == io.EOF || n == 0 {
				if str != "" {
					dataStream <- str
				}
				return
			}

			buf = buf[:n]
			index := bytes.IndexByte(buf, '\n')

			if index != -1 {
				str += string(buf[:index])
				dataStream <- str
				str = string(buf[index+1:])
			} else {
				str += string(buf)
			}
		}
	}()
	return dataStream
}

const FileName string = "message.txt"

func main() {

	file, err := os.Open(FileName)

	if err != nil {
		log.Fatal("Error During Open File")
	}

	readerChan := getLinesChannel(file)

	for v := range readerChan {
		fmt.Println("read:", v)
	}
}
