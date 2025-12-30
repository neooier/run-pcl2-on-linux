package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func detectCommand() string {
	if override := os.Getenv("JAVA_PROXY_CMD"); override != "" {
		return override
	}

	base := strings.ToLower(filepath.Base(os.Args[0]))
	base = strings.TrimSuffix(base, ".exe")
	if base == "" {
		return "java"
	}
	return base
}

func main() {
	serverURL := os.Getenv("JAVA_PROXY_SERVER")
	if serverURL == "" {
		serverURL = "http://localhost:8080/run"
	}

	cmdName := detectCommand()
	args := os.Args[1:]

	argBytes, err := json.Marshal(args)
	if err != nil {
		log.Fatalf("failed to encode args: %v", err)
	}

    req, err := http.NewRequest(http.MethodPost, serverURL, nil)
    if err != nil {
        log.Fatalf("failed to create request: %v", err)
    }

    req.ContentLength = 0
    req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("X-Cmd", cmdName)
	req.Header.Set("X-Args", string(argBytes))

	client := &http.Client{Transport: &http.Transport{DisableCompression: true}}

	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("failed to reach server: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		io.Copy(os.Stderr, resp.Body)
		os.Exit(1)
	}

	_, _ = io.Copy(os.Stdout, resp.Body)

	exitCode := 0
	if val := resp.Trailer.Get("X-Exit-Code"); val != "" {
		if n, convErr := strconv.Atoi(val); convErr == nil {
			exitCode = n
		} else {
			exitCode = 1
		}
	}

	os.Exit(exitCode)
}
