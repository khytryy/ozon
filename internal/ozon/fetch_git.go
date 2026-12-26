package ozon

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strings"

	"github.com/Shopify/go-lua"
	"github.com/khytryy/ozon/internal/build"
	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

// WARNING!!
// Stinky AI code. You have been warned.
func repoName(raw string) (string, error) {
	s := strings.TrimSpace(raw)

	var p string
	if strings.Contains(s, "://") {
		// https://, http://, ssh://, git://, file://
		u, err := url.Parse(s)
		if err != nil {
			return "", err
		}
		p = u.Path // Query and fragment are already excluded
	} else {
		// SCP-style: [user@]host:path, or a plain local path
		p = s[strings.LastIndex(s, ":")+1:]
	}

	p = strings.TrimRight(p, "/")
	p = strings.TrimSuffix(p, ".git")
	name := path.Base(p)

	if name == "" || name == "." || name == ".." || name == "/" {
		return "", errors.New("cannot determine repository name from " + raw)
	}
	return name, nil
}

func FetchGit(state *lua.State) int {
	fetchInfo := build.LuaToFetchGitInfo(state)

	step := build.Step{
		Name: fetchInfo.Name,
		Runner: func(progress *mpb.Progress) error {
			repo := fetchInfo.Repo
			tag, commit := fetchInfo.Tag.Tag, fetchInfo.Tag.Commit

			spinner := progress.AddSpinner(-1,
				mpb.BarRemoveOnComplete(),
				mpb.PrependDecorators(
					decor.Name(fmt.Sprintf("step %s: cloning %s...", fetchInfo.Name, repo)),
				),
			)

			defer spinner.SetTotal(-1, true)

			// Validate before touching the disk or network
			switch {
			case tag != "" && commit != "":
				return errors.New("set either a tag or a commit hash")
			case strings.HasPrefix(tag, "-"):
				return fmt.Errorf("invalid tag %q", tag)
			case commit != "" && !regexp.MustCompile(`^[0-9a-fA-F]{4,64}$`).MatchString(commit):
				return fmt.Errorf("invalid commit hash %q", commit)
			}

			dir, err := repoName(repo)
			if err != nil {
				return err
			}

			_, err = os.Stat(dir)
			if err == nil {
				return nil // Already fetched
			}

			// Each case is just a list of git commands
			var cmds [][]string
			switch {
			case tag != "" && fetchInfo.Shallow:
				cmds = [][]string{
					{"clone", "--depth", "1", "--branch", tag, "--", repo, dir},
				}
			case tag != "":
				cmds = [][]string{
					{"clone", "--", repo, dir},
					{"-C", dir, "checkout", "--detach", "refs/tags/" + tag},
				}
			case commit != "" && fetchInfo.Shallow:
				// Needs the full 40-character hash on some servers.
				cmds = [][]string{
					{"init", "--", dir},
					{"-C", dir, "remote", "add", "origin", repo},
					{"-C", dir, "fetch", "--depth", "1", "origin", commit},
					{"-C", dir, "checkout", "--detach", "FETCH_HEAD"},
				}
			case commit != "":
				cmds = [][]string{
					{"clone", "--", repo, dir},
					{"-C", dir, "checkout", "--detach", commit},
				}
			case fetchInfo.Shallow:
				cmds = [][]string{
					{"clone", "--depth", "1", "--", repo, dir},
				}
			default:
				cmds = [][]string{
					{"clone", "--", repo, dir},
				}
			}

			for _, args := range cmds {
				cmd := exec.Command("git", args...)
				var stderr bytes.Buffer
				cmd.Stderr = &stderr

				err := cmd.Run()
				if err != nil {
					return fmt.Errorf("clone failed: %w\n%s", err, stderr.String())
				}
			}
			return nil
		},
	}

	state.PushUserData(&step)
	return 1
}
