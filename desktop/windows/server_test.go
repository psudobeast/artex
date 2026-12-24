package main

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// fakeDocker makes an engine whose docker program is the given shell script.
func fakeDocker(t *testing.T, script string) (e *engine, log *[]string) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell")
	}
	dir := t.TempDir()
	docker := filepath.Join(dir, "docker")
	if err := os.WriteFile(docker, []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	log = &[]string{}
	return &engine{dir: dir, docker: docker, onStep: func(int, string) {}, onLog: func(s string) { *log = append(*log, s) }}, log
}

func TestWriteFilesKeepsTheSettings(t *testing.T) {
	e, _ := fakeDocker(t, "echo /var/lib/docker")
	password, err := e.writeFiles(context.Background())
	if err != nil {
		t.Skip("dist is empty: ", err) // it is filled by build-exe.sh
	}
	env, err := os.ReadFile(filepath.Join(e.dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile("^[0-9a-f]{48}$").MatchString(password) || !strings.Contains(string(env), "POSTGRES_PASSWORD="+password+"\n") {
		t.Errorf("no password in\n%s", env)
	}
	if strings.Contains(string(env), "ARTEX_HOST_") {
		t.Error("Docker's usual folder needs no setting")
	}
	if password, err := e.writeFiles(context.Background()); password != "" || err != nil {
		t.Error("the second start made a new password", err)
	}
	if again, _ := os.ReadFile(filepath.Join(e.dir, ".env")); string(again) != string(env) {
		t.Error("the second start changed .env")
	}
}

func TestWriteFilesWithAnotherStorageFolder(t *testing.T) {
	e, _ := fakeDocker(t, "echo /mnt/docker")
	if _, err := e.writeFiles(context.Background()); err != nil {
		t.Skip("dist is empty: ", err)
	}
	env, _ := os.ReadFile(filepath.Join(e.dir, ".env"))
	if want := "ARTEX_HOST_WORKSPACE_ROOT=/mnt/docker/volumes/quantixa_data/_data/tasks\n"; !strings.Contains(string(env), want) {
		t.Errorf("%s not in\n%s", want, env)
	}
}

func TestDownloadLimit(t *testing.T) {
	const hub = "unexpected status from HEAD request to https://registry-1.docker.io/v2/library/a/manifests/1: 429 Too Many Requests"
	e, log := fakeDocker(t, `case $1 in info) echo /var/lib/docker ;; buildx | compose) echo "`+hub+`"; exit 1 ;; *) exit 1 ;; esac`)
	if _, err := dist.Open("dist/server.tar.gz"); err != nil {
		t.Skip("dist is empty: ", err)
	}
	_, build := e.build(context.Background())
	up := e.up(context.Background())
	for _, err := range []error{build, up} {
		if err == nil || !strings.Contains(err.Error(), "download limit") {
			t.Error("does not name the limit: ", err)
		}
	}
	if n := strings.Count(strings.Join(*log, "\n"), "> docker buildx build"); n != 1 {
		t.Errorf("asked %d times", n)
	}
	for s, want := range map[string]bool{
		hub: true,
		"toomanyrequests: You have reached your pull rate limit. You may increase the limit by": true,
		"npm error 429 Too Many Requests - GET https://registry.npmjs.org/next":                 false,
	} {
		if downloadLimit.MatchString(s) != want {
			t.Errorf("%q: want %v", s, want)
		}
	}
}

func TestStopEndsTheSandboxesToo(t *testing.T) {
	e, log := fakeDocker(t, `[ "$1" = ps ] && echo aaa && echo bbb; exit 0`)
	if err := os.WriteFile(filepath.Join(e.dir, ".env"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	e.started = true
	if err := e.stop(context.Background()); err != nil || e.started {
		t.Fatal(err, e.started)
	}
	if want := []string{"> docker compose stop", "> docker stop -t 3 aaa bbb"}; !slices.Equal(*log, want) {
		t.Errorf("ran %q", *log)
	}
}

func TestStopWithoutServer(t *testing.T) {
	e, log := fakeDocker(t, "exit 0")
	if err := e.stop(context.Background()); err == nil || len(*log) != 0 {
		t.Error(err, *log)
	}
}

func TestSetupTokenIsTheNewest(t *testing.T) {
	line := "Setup token for the /setup page: "
	all := setupToken.FindAllStringSubmatch(line+strings.Repeat("a", 32)+"\n"+line+strings.Repeat("b", 32)+" x\n", -1)
	if len(all) != 2 || all[1][1] != strings.Repeat("b", 32) {
		t.Error(all)
	}
}

func TestLineWriter(t *testing.T) {
	var got []string
	w := &lineWriter{line: func(s string) { got = append(got, s) }}
	for _, s := range []string{"one\r\ntw", "o\n\n", "50%\r100%\rrest"} {
		_, _ = w.Write([]byte(s))
	}
	w.flush()
	if want := []string{"one", "two", "50%", "100%", "rest"}; !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
}
