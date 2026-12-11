package main_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

type releaseWorkflow struct {
	On struct {
		Dispatch struct {
			Inputs map[string]struct {
				Required bool
				Default  string
			} `yaml:"inputs"`
		} `yaml:"workflow_dispatch"`
	} `yaml:"on"`
	Jobs map[string]struct {
		Steps []struct {
			Name string
			Run  string
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

func readReleaseWorkflow(t *testing.T) releaseWorkflow {
	t.Helper()
	data, err := os.ReadFile("../../.github/workflows/release.yml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow releaseWorkflow
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	return workflow
}

func releaseCommand(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_AUTHOR_NAME=Release Test", "GIT_AUTHOR_EMAIL=release@example.invalid", "GIT_COMMITTER_NAME=Release Test", "GIT_COMMITTER_EMAIL=release@example.invalid")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func runReleaseStep(t *testing.T, workflow releaseWorkflow, job, name, dir string, env ...string) (string, error) {
	t.Helper()
	for _, step := range workflow.Jobs[job].Steps {
		if step.Name == name {
			cmd := exec.Command("bash", "--noprofile", "--norc", "-e", "-o", "pipefail", "-c", step.Run)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), env...)
			out, err := cmd.CombinedOutput()
			return string(out), err
		}
	}
	t.Fatalf("missing release step %s/%s", job, name)
	return "", nil
}

func TestReleaseWorkflowCIGate(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	var ci struct {
		On struct {
			Push     struct{ Branches []string }
			PR       yaml.Node `yaml:"pull_request"`
			PRTarget yaml.Node `yaml:"pull_request_target"`
			Dispatch yaml.Node `yaml:"workflow_dispatch"`
		}
		Jobs map[string]struct {
			If   string
			Uses string
		}
	}
	if err := yaml.Unmarshal(data, &ci); err != nil {
		t.Fatal(err)
	}
	if strings.Join(ci.On.Push.Branches, ",") != "main,renovate/**" {
		t.Fatalf("push checks must cover main and Renovate branch HEADs only: %v", ci.On.Push.Branches)
	}
	if ci.On.PR.Kind == 0 || ci.On.PRTarget.Kind != 0 || ci.On.Dispatch.Kind == 0 {
		t.Fatal("CI must test PR merge commits and retain manual dispatch")
	}
	// The job condition is the Actions public boundary for event routing.
	if ci.Jobs["test"].If != "" {
		t.Fatal("PR merge checks and Renovate HEAD checks must both run, including fallback PRs")
	}
	for name, job := range ci.Jobs {
		if strings.Contains(job.Uses, "release.yml") {
			t.Fatalf("CI job %s must not publish releases", name)
		}
	}
}

func TestPRArtifactsWorkflow(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct {
			Steps []struct {
				Name string
				ID   string
				If   string
				Uses string
				Run  string
				With map[string]string
			}
		}
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	if len(workflow.Jobs) != 1 {
		t.Fatal("CI must use one job without event-specific skipped jobs")
	}
	uploads := make(map[string]string)
	for _, job := range workflow.Jobs {
		for _, step := range job.Steps {
			if strings.HasPrefix(step.Uses, "actions/upload-artifact@") {
				if step.If != "github.event_name == 'pull_request'" {
					t.Fatal("test artifacts require a PR event")
				}
				uploads[step.With["name"]] = step.With["path"]
				if step.With["retention-days"] != "14" || step.With["if-no-files-found"] != "error" {
					t.Fatal("artifact retention and missing-file guards must remain")
				}
			}
			if step.Name == "Find pull request" {
				t.Fatal("PR artifacts must use the event context without an API lookup")
			}
			if strings.HasPrefix(step.Uses, "actions/checkout@") && step.With["ref"] != "${{ inputs.ref || github.sha }}" {
				t.Fatal("checkout must use the PR merge SHA, pushed HEAD, or selected release ref")
			}
			if step.ID == "build" && step.If != "github.event_name == 'pull_request'" {
				t.Fatal("test builds require a PR event")
			}
		}
	}
	want := map[string]string{
		"linux-amd64": "dist/linux_amd64/",
		"linux-arm64": "dist/linux_arm64/",
		"macos-amd64": "dist/darwin_amd64/",
		"macos-arm64": "dist/darwin_arm64/",
	}
	if len(uploads) != len(want) {
		t.Fatalf("want four independent PR artifacts, got %v", uploads)
	}
	for platform, path := range want {
		name := "dyndns-updater-pr-${{ github.event.pull_request.number }}-" + platform + "-${{ steps.build.outputs.short_sha }}"
		if uploads[name] != path {
			t.Errorf("artifact %s: got path %q, want %q", name, uploads[name], path)
		}
	}
}

func TestReleaseWorkflowResolve(t *testing.T) {
	workflow := readReleaseWorkflow(t)
	if !workflow.On.Dispatch.Inputs["version"].Required || workflow.On.Dispatch.Inputs["commit"].Default != "HEAD" || workflow.On.Dispatch.Inputs["commit"].Required {
		t.Fatal("dispatch must require version and default optional commit to HEAD")
	}
	dir := t.TempDir()
	// A non-main default branch proves that resolution does not hard-code main.
	releaseCommand(t, dir, "init", "--initial-branch=trunk")
	releaseCommand(t, dir, "commit", "--allow-empty", "-m", "first")
	first := releaseCommand(t, dir, "rev-parse", "HEAD")
	releaseCommand(t, dir, "commit", "--allow-empty", "-m", "tip")
	tip := releaseCommand(t, dir, "rev-parse", "HEAD")
	releaseCommand(t, dir, "checkout", "-b", "unmerged", first)
	releaseCommand(t, dir, "commit", "--allow-empty", "-m", "unmerged")
	unmerged := releaseCommand(t, dir, "rev-parse", "HEAD")
	releaseCommand(t, dir, "checkout", "trunk")
	releaseCommand(t, dir, "checkout", "--detach", tip)
	for _, tc := range []struct{ name, input, want string }{
		{"ancestor", first, first},
		{"head", "HEAD", tip},
		{"unmerged", unmerged, ""},
		{"missing", "missing-commit", ""},
		{"option", "--all", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "output")
			out, err := runReleaseStep(t, workflow, "resolve", "Resolve commit", dir,
				"RELEASE_TAG=v1.2.3", "RELEASE_COMMIT="+tc.input, "GITHUB_OUTPUT="+output)
			if tc.want == "" {
				if err == nil {
					t.Fatalf("invalid commit accepted: %s", out)
				}
				if data, _ := os.ReadFile(output); len(data) != 0 {
					t.Fatalf("rejected commit emitted output: %s", data)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolve: %v\n%s", err, out)
			}
			got, err := os.ReadFile(output)
			if err != nil || string(got) != fmt.Sprintf("commit=%s\n", tc.want) {
				t.Fatalf("want release commit %s, got %q (%v)", tc.want, got, err)
			}
		})
	}
}

func TestReleaseWorkflowTagResolutionAndPublish(t *testing.T) {
	workflow := readReleaseWorkflow(t)
	for _, existing := range []string{"absent", "matching", "matching_annotated", "conflicting"} {
		t.Run(existing, func(t *testing.T) {
			dir := t.TempDir()
			releaseCommand(t, dir, "init", "--initial-branch=trunk")
			releaseCommand(t, dir, "commit", "--allow-empty", "-m", "first")
			first := releaseCommand(t, dir, "rev-parse", "HEAD")
			releaseCommand(t, dir, "commit", "--allow-empty", "-m", "release")
			target := releaseCommand(t, dir, "rev-parse", "HEAD")
			releaseCommand(t, dir, "commit", "--allow-empty", "-m", "default branch tip")
			remote := t.TempDir()
			releaseCommand(t, remote, "init", "--bare")
			releaseCommand(t, dir, "remote", "add", "origin", remote)
			if existing == "matching" {
				releaseCommand(t, dir, "tag", "v1.2.3", target)
			} else if existing == "matching_annotated" {
				releaseCommand(t, dir, "tag", "--annotate", "--message", "release", "v1.2.3", target)
			} else if existing == "conflicting" {
				releaseCommand(t, dir, "tag", "v1.2.3", first)
			}
			if existing != "absent" {
				releaseCommand(t, dir, "push", "origin", "refs/tags/v1.2.3")
			}
			bin := t.TempDir()
			calls := filepath.Join(bin, "calls")
			if err := os.WriteFile(filepath.Join(bin, "gh"), []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$RELEASE_TEST_CALLS\"\n"), 0700); err != nil {
				t.Fatal(err)
			}
			output := filepath.Join(t.TempDir(), "output")
			out, err := runReleaseStep(t, workflow, "resolve", "Resolve commit", dir,
				"RELEASE_TAG=v1.2.3", "RELEASE_COMMIT="+target, "GITHUB_OUTPUT="+output)
			if existing == "conflicting" {
				if err == nil {
					t.Fatalf("resolve accepted conflicting tag: %s", out)
				}
				if data, _ := os.ReadFile(output); len(data) != 0 {
					t.Fatalf("conflicting tag emitted resolved commit: %s", data)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolve: %v\n%s", err, out)
			}
			resolved, err := os.ReadFile(output)
			if err != nil || string(resolved) != "commit="+target+"\n" {
				t.Fatalf("unexpected resolved commit: %q (%v)", resolved, err)
			}
			releaseCommand(t, dir, "checkout", "--detach", target)
			out, err = runReleaseStep(t, workflow, "release", "Publish release", dir,
				"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "RELEASE_TAG=v1.2.3", "RELEASE_TEST_CALLS="+calls)
			if err != nil {
				t.Fatalf("publish: %v\n%s", err, out)
			}
			data, err := os.ReadFile(calls)
			want := "release\ncreate\nv1.2.3\ndist/*.tar.gz\ndist/checksums.txt\n--target\n" + target + "\n--generate-notes\n"
			if err != nil || string(data) != want {
				t.Fatalf("unexpected release request: %q, want %q (%v)", data, want, err)
			}
			if strings.HasPrefix(existing, "matching") {
				if got := releaseCommand(t, remote, "rev-parse", "refs/tags/v1.2.3^{commit}"); got != target {
					t.Fatalf("remote tag points to %s, want tested commit %s", got, target)
				}
			} else if got := releaseCommand(t, remote, "tag", "--list"); got != "" {
				t.Fatalf("workflow created a tag instead of delegating to gh: %s", got)
			}
		})
	}
}

func TestReleaseWorkflowVersion(t *testing.T) {
	workflow := readReleaseWorkflow(t)
	for _, version := range []string{"v1.2.3", "v0.0.0", "1.2.3", "v01.2.3", "v1.2.3-rc.1", "v1.2.3\necho bad", ""} {
		t.Run(fmt.Sprintf("case_%d", len(version))+strings.ReplaceAll(version, "\n", "_"), func(t *testing.T) {
			_, err := runReleaseStep(t, workflow, "resolve", "Validate release tag", t.TempDir(), "RELEASE_TAG="+version)
			valid := version == "v1.2.3" || version == "v0.0.0"
			if (err == nil) != valid {
				t.Fatalf("version %q: expected valid=%v, got %v", version, valid, err)
			}
		})
	}
}
