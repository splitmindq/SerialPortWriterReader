package main

import (
	"context"
	"fmt"
	"go.bug.st/serial"
	"lab1/cfg"
	"log"
	"strings"
	"time"
)

func main() {
	config := cfg.NewConfig()

	var lenPorts = len(config.Ports)
	var portsToWrite []string

	//список портов для записи
	if lenPorts%2 == 0 {
		for i := 0; i < lenPorts; i += 2 {
			portsToWrite = append(portsToWrite, config.Ports[i])
		}
	}

	for i := 0; i < len(portsToWrite); i++ {
		fmt.Println("Choose Port To Write:", i, " ", portsToWrite[i])
	}

	var option int8
	fmt.Scanf("%d", &option)

	portToRead := config.Ports[(option*2)+1]

	// Открытие порта для записи
	writePort, err := serial.Open(portsToWrite[option], &config.Mode)
	if err != nil {
		log.Fatal("cannot open port to write:", err)
	}
	defer writePort.Close()

	var message string
	fmt.Print("Enter Message: ")
	fmt.Scanf("%s", &message)
	message += "\n\r"

	// Запись в порт с тайм-аутом
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	writeDone := make(chan struct{})
	go func() {
		n, err := writePort.Write([]byte(message))
		if err != nil {
			log.Println("cannot write to port:", err)
		} else {
			fmt.Printf("Wrote %d bytes\n", n)
		}
		close(writeDone)
	}()

	select {
	case <-ctx.Done():
		log.Fatal("time(5 seconds) exceeded while waiting for port to write")
	case <-writeDone:
	}

	// Открытие порта для чтения
	readPort, err := serial.Open(portToRead, &config.Mode)
	if err != nil {
		log.Fatal("cannot open port to read:", err)
	}
	defer readPort.Close()

	// Чтение из порта с тайм-аутом
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	readDone := make(chan struct{})
	go func() {
		buff := make([]byte, len(message))
		for {
			n, err := readPort.Read(buff)
			if err != nil {
				log.Println("cannot read from port:", err)
				break
			}
			if n == 0 && len(message) > 0 {
				fmt.Println("\nEOF")
				break
			}

			fmt.Println(string(buff[:n]))

			if strings.Contains(message, string(buff[:n])) {
				break
			}
		}
		close(readDone)
	}()

	select {
	case <-ctx.Done():
		log.Fatal("time(5 seconds) exceeded while waiting for port to read")
	case <-readDone:
	}
}
