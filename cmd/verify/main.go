// Command verify is the full build check: format, vet, tests.
//
//	go run ./cmd/verify
//
// It stops at the first failing step and exits non-zero. It needs nothing but
// the Go toolchain, so it runs the same on Windows, macOS and Linux.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strings"
)

func main() {
	steps := []struct {
		name string
		run  func() error
	}{
		{"format (gofmt -l .)", checkFormat},
		{"vet (go vet ./...)", vet},
		{"test (go test ./...)", test},
	}
	for i, step := range steps {
		fmt.Printf("[%d/%d] %s\n", i+1, len(steps), step.name)
		if err := step.run(); err != nil {
			fmt.Println(err)
			fmt.Println("VERIFY FAILURE")
			os.Exit(1)
		}
	}
	fmt.Println("VERIFY SUCCESS")
}

func checkFormat() error {
	out, err := exec.Command("gofmt", "-l", ".").CombinedOutput()
	if err != nil {
		return fmt.Errorf("gofmt failed: %v\n%s", err, out)
	}
	if files := strings.TrimSpace(string(out)); files != "" {
		return fmt.Errorf("not formatted — run gofmt -w . to fix:\n%s", files)
	}
	return nil
}

func vet() error {
	cmd := exec.Command("go", "vet", "./...")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

type event struct {
	Action  string
	Package string
	Test    string
	Output  string
}

type result struct {
	action string
	output strings.Builder
}

// test runs the tests and prints a summary that counts every leaf test, so a
// table-driven test with five cases counts as five.
func test() error {
	cmd := exec.Command("go", "test", "-json", "./...")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return err
	}

	results := map[string]*result{}
	var buildOutput strings.Builder
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		var e event
		if json.Unmarshal(scanner.Bytes(), &e) != nil {
			buildOutput.WriteString(scanner.Text() + "\n")
			continue
		}
		if e.Test == "" {
			if e.Action == "output" && strings.HasPrefix(e.Output, "FAIL") || e.Action == "build-output" {
				buildOutput.WriteString(e.Output)
			}
			continue
		}
		key := e.Package + " " + e.Test
		r := results[key]
		if r == nil {
			r = &result{}
			results[key] = r
		}
		switch e.Action {
		case "output":
			r.output.WriteString(e.Output)
		case "pass", "fail", "skip":
			r.action = e.Action
		}
	}
	_, _ = io.Copy(io.Discard, stdout)
	waitErr := cmd.Wait()

	keys := make([]string, 0, len(results))
	for key := range results {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	run, failures, skipped := 0, 0, 0
	for _, key := range keys {
		if !isLeaf(key, keys) {
			continue
		}
		run++
		switch results[key].action {
		case "fail":
			failures++
			fmt.Printf("--- FAIL: %s\n%s", key, results[key].output.String())
		case "skip":
			skipped++
		}
	}

	fmt.Println()
	fmt.Println("Results:")
	fmt.Println()
	fmt.Printf("Tests run: %d, Failures: %d, Skipped: %d\n", run, failures, skipped)
	fmt.Println()

	if waitErr != nil {
		if failures == 0 {
			return fmt.Errorf("go test failed:\n%s%s", buildOutput.String(), stderr.String())
		}
		return fmt.Errorf("%d test(s) failed", failures)
	}
	return nil
}

// isLeaf reports whether key has no subtests among keys.
func isLeaf(key string, keys []string) bool {
	prefix := key + "/"
	for _, other := range keys {
		if strings.HasPrefix(other, prefix) {
			return false
		}
	}
	return true
}
