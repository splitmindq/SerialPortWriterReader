package cfg

import (
	"go.bug.st/serial"
	"log"
)

type Config struct {
	Ports []string
	Mode  serial.Mode
}

func NewConfig() *Config {

	ports, err := serial.GetPortsList()

	if err != nil {
		log.Fatal("Ports are not founded", err)
	}

	if len(ports) == 0 {
		log.Fatal("Port are not founded")
	}

	var config Config

	//config - > ports
	config.Ports = ports

	var mode serial.Mode
	// -> basic serial ports configuration
	mode.Parity = serial.NoParity
	mode.BaudRate = 9600
	mode.StopBits = 1
	mode.DataBits = 8

	//config -> mode
	config.Mode = mode

	return &config
}
