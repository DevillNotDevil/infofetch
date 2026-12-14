// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

func detectGit(i *Info, wantDirty bool) bool {
	root, gitDir := findGitDir()
	if root == "" || gitDir == "" {
		return false
	}
	head := strings.TrimSpace(readText(filepath.Join(gitDir, "HEAD")))
	branch, commit := "", ""
	if ref, ok := strings.CutPrefix(head, "ref: "); ok {
		branch = strings.TrimPrefix(ref, "refs/heads/")
		commit = resolveGitRef(gitDir, ref)
		if branch == ref {
			branch = ref
		}
	} else {
		commit = head
		branch = "detached"
	}
	if len(commit) > 7 {
		commit = commit[:7]
	}

	remote := gitRemote(gitDir, "origin")
	git := Git{Repo: filepath.Base(root), Branch: branch, Commit: commit, Remote: remote}
	if wantDirty && have("git") {
		if out, err := run(700*time.Millisecond, "git", "-C", root, "status", "--porcelain", "-uno"); err == nil {
			dirty := false
			for _, line := range strings.Split(out, "\n") {
				if strings.TrimSpace(line) != "" {
					dirty = true
					break
				}
			}
			git.Dirty = &dirty
		}
	}
	i.Git = git
	return true
}

func findGitDir() (root, gitDir string) {
	dir, err := os.Getwd()
	if err != nil {
		return "", ""
	}
	for hops := 0; hops < 32; hops++ {
		candidate := filepath.Join(dir, ".git")
		if st, err := os.Stat(candidate); err == nil {
			if st.IsDir() {
				return dir, candidate
			}
			data := strings.TrimSpace(readText(candidate))
			if rest, ok := strings.CutPrefix(data, "gitdir: "); ok {
				path := rest
				if !filepath.IsAbs(path) {
					path = filepath.Join(dir, path)
				}
				return dir, filepath.Clean(path)
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", ""
}

func resolveGitRef(gitDir, ref string) string {
	for _, path := range []string{
		filepath.Join(gitDir, filepath.FromSlash(ref)),
		filepath.Join(gitDir, "refs", filepath.FromSlash(ref)),
	} {
		if v := readTrim(path); v != "" {
			return v
		}
	}
	for _, line := range strings.Split(readText(filepath.Join(gitDir, "packed-refs")), "\n") {
		if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
			continue
		}
		hash, name, ok := strings.Cut(strings.TrimSpace(line), " ")
		if ok && strings.TrimSpace(name) == ref {
			return strings.TrimSpace(hash)
		}
	}
	return ""
}

func gitRemote(gitDir, name string) string {
	inSection := false
	for _, line := range strings.Split(readText(filepath.Join(gitDir, "config")), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inSection = strings.EqualFold(line, `[remote "`+name+`"]`)
			continue
		}
		if !inSection {
			continue
		}
		if value, ok := strings.CutPrefix(line, "url"); ok {
			value = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(value), "="))
			value = strings.TrimSuffix(value, ".git")
			value = strings.TrimSuffix(value, "/")
			if i := strings.LastIndexAny(value, ":/"); i >= 0 {
				return value[i+1:]
			}
			return value
		}
	}
	return ""
}
