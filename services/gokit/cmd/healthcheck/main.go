package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:8080/health/ready", nil)
	if err != nil {
		exit(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		exit(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		exit(fmt.Errorf("readiness returned %s", response.Status))
	}
}

func exit(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
