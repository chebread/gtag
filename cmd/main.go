package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/alecthomas/kong"
)

func main() {
	// lx-prompt: ...
	// lx-dep: github.com/alecthomas/kong, os, os/exec, time, fmt, strings, strconv

	type tagCmd struct{}
	type pushCmd struct{}
	type untagCmd struct{}
	var cli struct {
		Tag   tagCmd   `cmd:"" help:"Create a new blog post tag with an auto-incrementing suffix (post/YYYY-MM-DD-NN)"`
		Push  pushCmd  `cmd:"" help:"Push the most recent blog post tag to origin"`
		Untag untagCmd `cmd:"" help:"Delete the most recent blog post tag locally and from origin"`
	}
	ctx := kong.Parse(&cli)
	getLatestPostTag := func() string {
		out, _ := exec.Command("git", "tag", "-l", "post/*", "--sort=-v:refname").Output()
		tags := strings.Fields(string(out))
		if len(tags) == 0 {
			return ""
		}
		return tags[0]
	}
	switch ctx.Command() {
	case "tag":
		today := time.Now().Format("2006-01-02")
		out, _ := exec.Command("git", "tag", "-l", "post/"+today+"-*").Output()
		tags := strings.Fields(string(out))
		maxSuffix := 0
		for _, t := range tags {
			parts := strings.Split(t, "-")
			if len(parts) > 0 {
				val, _ := strconv.Atoi(parts[len(parts)-1])
				if val > maxSuffix {
					maxSuffix = val
				}
			}
		}
		tagName := fmt.Sprintf("post/%s-%02d", today, maxSuffix+1)
		cmd := exec.Command("git", "tag", tagName)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			os.Exit(1)
		}
		fmt.Printf("Created local tag: %s\n", tagName)
	case "push":
		tagName := getLatestPostTag()
		if tagName == "" {
			fmt.Println("No post tags found to push.")
			return
		}
		fmt.Printf("Pushing tag to origin: %s\n", tagName)
		cmd := exec.Command("git", "push", "origin", "tag", tagName)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			os.Exit(1)
		}
	case "untag":
		tagName := getLatestPostTag()
		if tagName == "" {
			fmt.Println("No post tags found to undo.")
			return
		}

		fmt.Printf("Deleting local tag: %s\n", tagName)
		deleteLocal := exec.Command("git", "tag", "-d", tagName)
		if err := deleteLocal.Run(); err != nil {
			fmt.Printf("Warning: Failed to delete local tag %s (it might not exist)\n", tagName)
		}

		remoteCheck := exec.Command("git", "remote", "get-url", "origin")
		if err := remoteCheck.Run(); err != nil {
			fmt.Println("No remote 'origin' found. Skipping remote tag deletion.")
			return
		}

		fmt.Printf("Deleting remote tag from origin: %s\n", tagName)
		deleteRemote := exec.Command("git", "push", "origin", "--delete", tagName)
		deleteRemote.Stdout = os.Stdout
		deleteRemote.Stderr = os.Stderr
		if err := deleteRemote.Run(); err != nil {
			fmt.Printf("Note: Could not delete remote tag %s (maybe already deleted?)\n", tagName)
		}
	}
}
