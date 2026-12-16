package strategy

import (
	"context"
	"fmt"
	"log"

	"github.com/goharbor/go-client/pkg/harbor"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/project"
)

type HarborStrategy struct {
}

func (strategy *HarborStrategy) Execute() error {
	cfg := &harbor.ClientSetConfig{
		URL:      "https://harbor-url.de", // Basis-URL ohne /api/v2.0
		Username: "user",
		Password: "passwort",
		Insecure: false, // auf true setzen bei selbstsignierten Zertifikaten
	}

	cs, err := harbor.NewClientSet(cfg)

	params := project.NewListProjectsParams().WithContext(context.Background())
	resp, err := cs.V2().Project.ListProjects(context.Background(), params)
	if err != nil {
		log.Fatalf("Fehler beim Abrufen der Projekte: %v", err)
	}

	for _, p := range resp.Payload {
		fmt.Printf("Projekt: %s (ID: %d)\n", p.Name, p.ProjectID)
	}

	return nil
}
