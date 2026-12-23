package main

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// buildOe builds the CLI once per test into t.TempDir and returns its path.
func buildOe(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "oe")
	build := exec.Command("go", "build", "-o", bin, "./cmd/openemergence")
	build.Dir = filepath.Join("..", "..")
	out, err := build.CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

// startOeServe runs `oe serve --seed 1 --port <port>` with extra env and args,
// kills it when the test ends, and returns the started process.
func startOeServe(t *testing.T, bin, port string, env []string, args ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(bin, append([]string{"serve", "--seed", "1", "--port", port}, args...)...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout, cmd.Stderr = nil, nil
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() })
	return cmd
}

// waitState polls http://<host>:<port>/api/state until it answers, up to 10s.
func waitState(t *testing.T, host, port string) bool {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		c, err := net.DialTimeout("tcp", host+":"+port, time.Second)
		if err == nil {
			_ = c.Close()
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false
}

// TestG5M4bAddrEnvDefault pins the container-side half of M4b: serve's bind
// address defaults to OPENEMERGENCE_ADDR when set, so the Dockerfile
// (CMD ["serve"] pinned by checks/M8.sh, GOAL-1 "a Dockerfile builds and runs
// openemergence serve") can set ENV OPENEMERGENCE_ADDR=0.0.0.0 and stay
// reachable through `docker run -p`. Red before the env default exists: the
// binary binds 127.0.0.1 and 127.0.0.2 refuses the connection.
func TestG5M4bAddrEnvDefault(t *testing.T) {
	bin := buildOe(t)
	startOeServe(t, bin, "8992", []string{"OPENEMERGENCE_ADDR=127.0.0.2"})
	if !waitState(t, "127.0.0.2", "8992") {
		t.Fatal("serve did not bind OPENEMERGENCE_ADDR=127.0.0.2 (env default missing)")
	}
}

// TestG5M4bAddrFlagOverridesEnv pins the precedence: an explicit --addr wins
// over the environment, so a host can override the container default.
func TestG5M4bAddrFlagOverridesEnv(t *testing.T) {
	bin := buildOe(t)
	startOeServe(t, bin, "8993", []string{"OPENEMERGENCE_ADDR=127.0.0.2"}, "--addr", "127.0.0.1")
	if !waitState(t, "127.0.0.1", "8993") {
		t.Fatal("--addr 127.0.0.1 did not win over OPENEMERGENCE_ADDR")
	}
	if c, err := net.DialTimeout("tcp", "127.0.0.2:8993", time.Second); err == nil {
		_ = c.Close()
		t.Fatal("127.0.0.2:8993 answered despite --addr 127.0.0.1")
	}
}

// TestG5M4bDockerfileCmdServeEnv pins the Dockerfile shape both yardsticks
// need: CMD stays exactly ["serve"] (checks/M8.sh, goal-1 contract) and the
// reachability comes from ENV OPENEMERGENCE_ADDR=0.0.0.0 instead of a CMD
// argument.
func TestG5M4bDockerfileCmdServeEnv(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "Dockerfile"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if !containsLine(s, `CMD ["serve"]`) {
		t.Fatal(`Dockerfile CMD is not exactly ["serve"] (checks/M8.sh pins it)`)
	}
	if !containsLine(s, `ENV OPENEMERGENCE_ADDR=0.0.0.0`) {
		t.Fatal("Dockerfile lacks ENV OPENEMERGENCE_ADDR=0.0.0.0 (container reachability)")
	}
}

func containsLine(s, line string) bool {
	for _, l := range splitLines(s) {
		if l == line {
			return true
		}
	}
	return false
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}
