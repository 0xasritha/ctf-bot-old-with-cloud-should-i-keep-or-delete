package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type CTFBotMode int

const (
	Passive CTFBotMode = iota
	Override
)

type CTFBot struct {
	Mode       CTFBotMode
	Challenges []*Challenge
	CloudDeployer
	DNSRecordCreator
	RepoPath string
}

func NewCTFBot(mode CTFBotMode, deployer CloudDeployer, repoPath string) (*CTFBot, error) {
	challenges := make([]*Challenge, 0)

	fileSystem := os.DirFS(repoPath)
	// gets all dirs that contain an `info.yaml` #TODO: make this also accept info.yml, + entire thing is case insensitive
	infoPaths, err := fs.Glob(fileSystem, "*/*/info.yaml")
	if err != nil {
		return nil, err
	}
	for _, infoPath := range infoPaths {
		if challName, ok := extractChallName(infoPath); ok {
			// #TODO: try to trigger edge cases for this
			challenges = append(challenges, &Challenge{
				name:     challName,                      // get the directory right in front of info.yaml
				path:     filepath.Dir(infoPath),         // misc/holl
				category: extractChallCategory(infoPath), // get the first directory
			})
		} else {
			return nil, fmt.Errorf("weird path? #TODO")
		}
	}
	return &CTFBot{
		Challenges:    challenges,
		Mode:          mode,
		CloudDeployer: deployer,
		RepoPath:      repoPath,
	}, nil
}

func extractChallName(path string) (string, bool) {
	// #TODO: check this regex over
	// ^.+/      consume everything up to the last slash before our target
	// ([^/]+)   capture one or more non-slash chars
	// /info\.yaml$  literal match of "/info.yaml" at end of string
	re := regexp.MustCompile(`^.+/([^/]+)/info\.yaml$`)
	matches := re.FindStringSubmatch(path)
	if len(matches) < 2 {
		return "", false
	}
	return matches[1], true
}

func extractChallCategory(path string) string {
	// Split into at most 2 parts on the first "/"
	parts := strings.SplitN(path, "/", 2)
	return parts[0]
}

func (cb *CTFBot) DeployChallenges() {
	// #TODO: don't crash upon one challenge erroring, return list of errors per challenge
	for _, chall := range cb.Challenges {
		if err := cb.Deploy(chall); err != nil {
			//#TODO: handle error
		}
	}
}
