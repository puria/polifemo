package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"dagger.io/dagger"
)

func main() {
	ctx := context.Background()

	c, err := dagger.Connect(ctx, dagger.WithLogOutput(os.Stdout))
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	// Use git SHA if present
	sha := os.Getenv("GITHUB_SHA")
	if sha == "" {
		sha = "dev"
	}
	imageTag := fmt.Sprintf("ghcr.io/puria/polifemo:%s", sha)

	// Mount source code from host
	src := c.Host().Directory(".")

	// Build binary inside a Go container
	builder := c.Container().
		From("golang:1.25").
		WithDirectory("/src", src).
		WithWorkdir("/src").
		WithExec([]string{"go", "build", "-o", "polifemo", "main.go"})

	// Create a minimal runtime image
	runtime := c.Container().
		From("gcr.io/distroless/base-debian12").
		WithFile("/polifemo", builder.File("/src/polifemo")).
		WithExposedPort(8080).
		WithEntrypoint([]string{"/polifemo"})

	// Publish to registry
	addr, err := runtime.Publish(ctx, imageTag)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("✅ Built and pushed Polifemo: %s\n", addr)
}
