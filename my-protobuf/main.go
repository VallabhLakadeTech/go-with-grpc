package main

import (
	"fmt"
	"log"
	"time"

	"github.com/VallabhLakadeTech/go-with-grpc/my-protobuf/basic"
)

type logWriter struct {
}

func (writer logWriter) Write(bytes []byte) (int, error) {
	return fmt.Println(time.Now().Format("01:01:26")+" ", string(bytes))
}

func main() {

	log.SetFlags(0)
	log.SetOutput(new(logWriter))

	basic.Greetings("Vallabh Lakade")
	basic.GreetUser()

	fmt.Println("Converting Protobuf to JSON:")
	basic.ProtoToJson()

	fmt.Println("Converting JSON to Protobuf:")
	basic.JsonToProto()
}
