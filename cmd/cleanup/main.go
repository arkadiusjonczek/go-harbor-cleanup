package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/arkadiusjonczek/containerconfig-go/configuration"
)

type CleanupStrategy interface {
	Execute() error
}

type TestStrategy struct{}

func (s *TestStrategy) Execute() error {
	fmt.Println("TestStrategy execute")
	return nil
}

type AnotherTestStrategy struct{}

func (s *AnotherTestStrategy) Execute() error {
	fmt.Println("AnotherTestStrategy execute")
	return nil
}

var strategies = map[string]CleanupStrategy{
	"TestStrategy":        &TestStrategy{},
	"AnotherTestStrategy": &AnotherTestStrategy{},
}

type AppConfiguration struct {
	Strategy string
}

func main() {
	fmt.Println("Harbor Cleanup")

	builder := configuration.NewBuilder[AppConfiguration]()
	builder.Env("Strategy").SetOptional().WithDefault("TestStrategy")

	appConfiguration, err := builder.Build()
	if err != nil {
		log.Fatal(err)
	}

	activeStrategies := strings.SplitSeq(appConfiguration.Strategy, ",")

	for name := range activeStrategies {
		strategy, ok := strategies[name]
		if !ok {
			log.Fatalf("Strategy %s is not supported", name)
		}
		err := strategy.Execute()
		if err != nil {
			fmt.Printf("Failed to execute strategy %s: %s\n", name, err)
		}
	}
}
