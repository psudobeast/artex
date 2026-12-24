package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The files the build script puts into dist: the server's source, its compose
// files, the demo and the logo.
//
//go:embed all:dist
var dist embed.FS

// Set by the build script. sourceTime is the commit time of the source in dist.
var (
	version    = "dev"
	revision   = ""
	sourceTime = "0"
)

const (
	localServer = "http://127.0.0.1:8787"
	project     = "quantixa"
	sourceLabel = "quantixa.source"
)

// images are what the server consists of. Their names are fixed in the compose file.
var images = []struct{ tag, dockerfile string }{
	{"artex-runner:local", "Dockerfile.runner"},
	{"artex-egress-proxy:local", "Dockerfile.egress-proxy"},
	{"artex-worker:local", "Dockerfile.worker"},
	{"artex:local", "Dockerfile"},
}

var steps = []string{"Start Docker Desktop", "Download and build the server", "Start the server"}

// problem is an error with a text for the user.
type problem struct {
	text        string
	needsDocker bool
}

func (p *problem) Error() string { return p.text }

// engine runs the QUANTIXA server on this PC with Docker Desktop.
type engine struct {
	dir     string // holds the compose files, .env and the log
	docker  string // path of the docker program, once found
	onStep  func(step int, hint string)
	onLog   func(line string)
	started bool // set once the server runs
}

// start sets the server up if needed, starts it and returns the page to open.
func (e *engine) start(ctx context.Context) (string, error) {
	e.onStep(0, "Checking Docker Desktop.")
	if e.docker = findDocker(); e.docker == "" {
		if healthy(ctx) {
			return localServer + "/", nil
		}
		return "", &problem{"QUANTIXA runs in Docker Desktop, which is not installed on this PC. Install it, restart the PC if it asks you to, then choose Try again.", true}
	}
	if err := e.waitForDocker(ctx); err != nil {
		return "", err
	}
	mine, err := e.query(ctx, "ps", "-q", "--filter", "label=com.docker.compose.project="+project)
	if err != nil {
		return "", err
	}
	if mine == "" && healthy(ctx) {
		e.onLog("Another QUANTIXA server already runs on this PC. Using that one.")
		return localServer + "/", nil
	}
	built, err := e.build(ctx)
	if err != nil {
		return "", err
	}
	e.onStep(2, "This takes about a minute.")
	if err := e.up(ctx); err != nil {
		return "", err
	}
	e.started = true
	if built { // Docker's older image store keeps the images an update replaced: several gigabytes
		_ = e.run(ctx, nil, "image", "prune", "--force", "--filter", "label="+sourceLabel)
	}
	return e.firstPage(ctx), nil
}

func (e *engine) waitForDocker(ctx context.Context) error {
	launched := false
	for deadline := time.Now().Add(10 * time.Minute); ; {
		try, cancel := context.WithTimeout(ctx, 20*time.Second)
		system, err := e.query(try, "version", "--format", "{{.Server.Os}}")
		cancel()
		switch {
		case err == nil && system == "linux":
			return nil
		case err == nil:
			return &problem{text: "Docker Desktop is set to Windows containers. Right-click its icon next to the clock, choose Switch to Linux containers, then choose Try again."}
		case ctx.Err() != nil:
			return ctx.Err()
		case !launched:
			// docker.exe is in resources\bin of the folder that holds Docker Desktop.exe.
			desktop := filepath.Join(filepath.Dir(e.docker), "..", "..", "Docker Desktop.exe")
			if err := exec.Command(desktop).Start(); err != nil {
				return &problem{text: "Docker is not running. Start Docker Desktop, then choose Try again."}
			}
			launched = true
			e.onStep(0, "Waiting for Docker Desktop. If it asks you something, answer it there.")
		case time.Now().After(deadline):
			return &problem{text: "Docker Desktop did not start. Open it and follow any instructions it shows, then choose Try again."}
		}
		if err := sleep(ctx, 3*time.Second); err != nil {
			return err
		}
	}
}

// build makes the images that are missing or older than the source in this program.
func (e *engine) build(ctx context.Context) (built bool, err error) {
	want, _ := strconv.ParseInt(sourceTime, 10, 64)
	for i, image := range images {
		label, err := e.query(ctx, "image", "inspect", "--format", `{{index .Config.Labels "`+sourceLabel+`"}}`, image.tag)
		have, _ := strconv.ParseInt(label, 10, 64)
		if err == nil && have >= want {
			continue
		}
		e.onStep(1, fmt.Sprintf("Part %d of %d. You can keep using your PC, but keep this window open.", i+1, len(images)))
		for attempt := 1; ; attempt++ { // a finished step is not repeated, so trying again is cheap
			source, err := dist.Open("dist/server.tar.gz")
			if err != nil {
				return built, err
			}
			err = e.run(ctx, source, "buildx", "build", "--progress", "plain", "--load",
				"--label", sourceLabel+"="+sourceTime,
				"--build-arg", "ARTEX_VERSION="+version, "--build-arg", "ARTEX_REVISION="+revision,
				"--tag", image.tag, "--file", image.dockerfile, "-")
			source.Close()
			if err == nil {
				break
			}
			if ctx.Err() != nil {
				return built, ctx.Err()
			}
			if errors.As(err, new(*problem)) {
				return built, err
			}
			if attempt == 3 {
				return built, &problem{text: fmt.Sprintf("Part %d of %d could not be built. Check your internet connection and your free disk space, then choose Try again. Finished parts are kept.", i+1, len(images))}
			}
			e.onLog("Trying again.")
		}
		built = true
	}
	return built, nil
}

func (e *engine) up(ctx context.Context) error {
	password, err := e.writeFiles(ctx)
	if err != nil {
		return err
	}
	if _, err := e.query(ctx, "volume", "inspect", project+"_pgdata"); err == nil && password != "" {
		// The settings file is new but the database is not: give it the new password.
		if err := e.run(ctx, nil, "compose", "up", "-d", "--no-build", "--wait", "postgres"); err != nil {
			return failedStart(ctx, err)
		}
		if err := e.run(ctx, strings.NewReader("ALTER ROLE artex PASSWORD '"+password+"'"), "compose", "exec", "-T", "postgres", "psql", "-qU", "artex"); err != nil {
			return failedStart(ctx, err)
		}
	}
	if err := e.run(ctx, nil, "compose", "up", "-d", "--no-build"); err != nil {
		return failedStart(ctx, err)
	}
	for deadline := time.Now().Add(3 * time.Minute); !healthy(ctx); {
		if err := sleep(ctx, time.Second); err != nil {
			return err
		}
		if time.Now().After(deadline) {
			_ = e.run(ctx, nil, "compose", "logs", "--no-color", "--tail", "40", "artex")
			return failedStart(ctx, nil)
		}
	}
	return nil
}

func failedStart(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.As(err, new(*problem)) {
		return err
	}
	return &problem{text: "The server did not start. The reason is at the end of the details below."}
}

// writeFiles writes the compose files and, the first time, the settings. It
// returns the database password if it made a new one.
func (e *engine) writeFiles(ctx context.Context) (password string, err error) {
	for _, name := range []string{"docker-compose.yml", "docker-compose.desktop.yml"} {
		b, err := dist.ReadFile("dist/" + name)
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(e.dir, name), b, 0o600); err != nil {
			return "", err
		}
	}
	env := filepath.Join(e.dir, ".env")
	if _, err := os.Stat(env); !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	password = secret()
	lines := []string{
		"# Settings of the QUANTIXA server on this PC. Do not delete this file.",
		"COMPOSE_PROJECT_NAME=" + project,
		"COMPOSE_FILE=docker-compose.yml" + string(os.PathListSeparator) + "docker-compose.desktop.yml",
		"POSTGRES_PASSWORD=" + password,
		"ARTEX_RUNNER_TOKEN=" + secret(),
	}
	// docker-compose.desktop.yml assumes Docker's usual storage folder.
	if root, err := e.query(ctx, "info", "--format", "{{.DockerRootDir}}"); err != nil {
		return "", err
	} else if root != "/var/lib/docker" {
		lines = append(lines,
			"ARTEX_HOST_WORKSPACE_ROOT="+root+"/volumes/"+project+"_data/_data/tasks",
			"ARTEX_HOST_AUDIT_ROOT="+root+"/volumes/"+project+"_data/_data/egress-audit",
			"ARTEX_HOST_KEYS_ROOT="+root+"/volumes/"+project+"_keys/_data")
	}
	return password, os.WriteFile(env, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}

func secret() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b) // never fails
	return hex.EncodeToString(b)
}

var setupToken = regexp.MustCompile(`Setup token for the /setup page: ([0-9a-f]{32})`)

// firstPage is the console, or the page that sets the password on a new server.
func (e *engine) firstPage(ctx context.Context) string {
	var status struct{ Initialized *bool }
	if body, err := get(ctx, "/api/auth/status"); err == nil && json.Unmarshal(body, &status) == nil &&
		status.Initialized != nil && !*status.Initialized {
		logs, _ := e.query(ctx, "compose", "logs", "--no-color", "--no-log-prefix", "artex")
		if all := setupToken.FindAllStringSubmatch(logs, -1); len(all) > 0 {
			return localServer + "/setup/#token=" + all[len(all)-1][1]
		}
	}
	return localServer + "/"
}

// stop ends the server and every test. Data stays in Docker's volumes.
func (e *engine) stop(ctx context.Context) error {
	if e.docker == "" {
		e.docker = findDocker()
	}
	if _, err := os.Stat(filepath.Join(e.dir, ".env")); err != nil || e.docker == "" {
		return &problem{text: "There is no server on this PC that this app could stop."}
	}
	e.onStep(0, "This takes about half a minute.")
	failed := &problem{text: "The server could not be stopped. Check that Docker Desktop is running."}
	if e.run(ctx, nil, "compose", "stop") != nil {
		return failed
	}
	// The sandboxes of tests are not part of the project. Commands may still run in them.
	sandboxes, err := e.query(ctx, "ps", "-q", "--filter", "label=artex.managed_by=artex-runner")
	if err != nil {
		return failed
	}
	if sandboxes != "" && e.run(ctx, nil, append([]string{"stop", "-t", "3"}, strings.Fields(sandboxes)...)...) != nil {
		return failed
	}
	e.started = false
	return nil
}

func (e *engine) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, e.docker, args...)
	cmd.Dir = e.dir
	// Docker's sign-in helpers are next to it.
	cmd.Env = append(os.Environ(), "PATH="+filepath.Dir(e.docker)+string(os.PathListSeparator)+os.Getenv("PATH"))
	cmd.WaitDelay = 5 * time.Second
	hideAndKillTree(cmd)
	return cmd
}

// query runs docker and returns what it prints.
func (e *engine) query(ctx context.Context, args ...string) (string, error) {
	out, err := e.command(ctx, args...).Output()
	return strings.TrimSpace(string(out)), err
}

// downloadLimit is what docker prints when Docker Hub refuses more downloads.
var downloadLimit = regexp.MustCompile(`docker\.io/\S*: 429 Too Many Requests|pull rate limit`)

// run runs docker and passes everything it prints to the log.
func (e *engine) run(ctx context.Context, stdin io.Reader, args ...string) error {
	e.onLog("> docker " + strings.Join(args, " "))
	cmd := e.command(ctx, args...)
	cmd.Stdin = stdin
	limited := false
	w := &lineWriter{line: func(s string) {
		limited = limited || downloadLimit.MatchString(s)
		e.onLog(s)
	}}
	cmd.Stdout, cmd.Stderr = w, w
	err := cmd.Run()
	w.flush()
	if err != nil {
		e.onLog("docker: " + err.Error())
		if limited {
			return &problem{text: "Your network has reached Docker's download limit. Sign in to Docker Desktop with a free account, or wait a few hours. Then choose Try again."}
		}
	}
	return err
}

// lineWriter passes complete lines on.
type lineWriter struct {
	mu   sync.Mutex
	buf  []byte
	line func(string)
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexAny(w.buf, "\r\n")
		if i < 0 {
			return len(p), nil
		}
		if s := strings.TrimSpace(string(w.buf[:i])); s != "" {
			w.line(s)
		}
		w.buf = w.buf[i+1:]
	}
}

func (w *lineWriter) flush() { _, _ = w.Write([]byte("\n")) }

func healthy(ctx context.Context) bool {
	var health struct{ OK bool }
	body, err := get(ctx, "/api/health")
	return err == nil && json.Unmarshal(body, &health) == nil && health.OK
}

func get(ctx context.Context, path string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, localServer+path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
