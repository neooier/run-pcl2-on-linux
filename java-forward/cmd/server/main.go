package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

type flushWriter struct {
	w       io.Writer
	flusher http.Flusher
}

func (f *flushWriter) Write(p []byte) (int, error) {
	n, err := f.w.Write(p)
	if err != nil {
		return n, err
	}
	f.flusher.Flush()
	return n, nil
}

func runHandler(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	cmdName := strings.TrimSpace(r.Header.Get("X-Cmd"))
	if cmdName == "" {
		http.Error(w, "missing X-Cmd header", http.StatusBadRequest)
		return
	}

	var args []string
	if rawArgs := r.Header.Get("X-Args"); rawArgs != "" {
		if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
			http.Error(w, "invalid X-Args header", http.StatusBadRequest)
			return
		}
	}

	// When args comes as a single string (e.g. ["-Xmx4G ..."]), split it by spaces.
	if len(args) == 1 {
		fields := strings.Fields(args[0])
		if len(fields) > 0 {
			args = fields
		}
	}

	originalArgs := append([]string(nil), args...)

	// Remove wrapper jar invocation: "-jar <...>/JavaWrapper.jar".
	filtered := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == "-jar" && i+1 < len(args) && strings.Contains(args[i+1], "JavaWrapper.jar") {
			i++ // skip the jar path
			continue
		}
		filtered = append(filtered, args[i])
	}
	args = filtered

	for i, a := range args {
		args[i] = normalizePathArg(a)
	}

	log.Printf("request from %s cmd=%s args=%v normalized=%v", r.RemoteAddr, cmdName, originalArgs, args)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	// Advertise trailer for exit code before writing body.
	w.Header().Add("Trailer", "X-Exit-Code")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	cmd := exec.Command(cmdName, args...)
	cmd.Stdin = r.Body

	writer := &flushWriter{w: w, flusher: flusher}
	stdout := io.MultiWriter(writer, os.Stdout)
	cmd.Stdout = stdout
	cmd.Stderr = writer

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(writer, "failed to start %s: %v\n", cmdName, err)
		w.Header().Set("X-Exit-Code", "-1")
		return
	}

	exitCode := 0
	if err := cmd.Wait(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}

	log.Printf("finished cmd=%s args=%v exit=%d", cmdName, args, exitCode)

	w.Header().Set("X-Exit-Code", fmt.Sprintf("%d", exitCode))
	flusher.Flush()
}

// normalizePathArg handles Wine-style paths and classpaths.
// For each arg, split by '=', then split each part by ';', normalize, and rejoin.
func normalizePathArg(arg string) string {
	parts := strings.Split(arg, "=")
	for i, part := range parts {
		segments := strings.Split(part, ";")
		for j, seg := range segments {
			normalized := strings.ReplaceAll(seg, "\\", "/")
			switch {
			case strings.HasPrefix(normalized, "Z:"):
				normalized = strings.TrimPrefix(normalized, "Z:")
			case strings.HasPrefix(normalized, "C:"):
				normalized = strings.Replace(normalized, "C:", "/home/jory/.wine/drive_c", 1)
			}
			segments[j] = normalized
		}

		if len(segments) > 1 {
			parts[i] = strings.Join(segments, ":")
		} else {
			parts[i] = segments[0]
		}
	}

	return strings.Join(parts, "=")
}

func main() {
	addr := os.Getenv("JAVA_PROXY_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	http.HandleFunc("/run", runHandler)

	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
