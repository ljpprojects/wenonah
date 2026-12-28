package main

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("path:", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func notImplemented() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotImplemented)
		w.Write([]byte("Not implemented"))
	})
}

func invokeGitService(service string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	cmd := exec.Command(service, "--http-backend-info-refs", cwd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}

	if err := cmd.Start(); err != nil {
		return "", err
	}

	builder := strings.Builder{}

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		builder.WriteString(scanner.Text())
		builder.WriteString("\n")
	}

	cmd.Process.Kill()

	return builder.String()[:builder.Len()-1], nil
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/info/refs", func(w http.ResponseWriter, r *http.Request) {
		service := r.URL.Query().Get("service")
		fmt.Println("Service", service)

		if service == "git-receive-pack" {
			r := RefsInfoSmartReply{
				Service: "git-receive-pack",
				Refs:    []Ref{},
				Capabilities: []Capability{
					AgentCap{Agent: WenonahAgentString},
				},
				IsSha1: true,
			}

			m := r.ToMessage()

			w.Header().Set("Content-Type", "application/x-git-receive-pack-advertisement")
			w.WriteHeader(http.StatusOK)
			w.Write(m.ToBytes())

			return
		}

		w.WriteHeader(http.StatusNotImplemented)
		w.Write([]byte("Not implemented"))
	})

	// # service=git-upload-pack

	mux.Handle("/", logMiddleware(notImplemented()))

	fmt.Println("Listening on :8448")
	log.Fatal(http.ListenAndServe(":8448", mux))
}
