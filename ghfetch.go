package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/tmshv/ghstars/github"

	tea "github.com/charmbracelet/bubbletea"
)

type GhstarsStartMsg struct{}
type GhstarsStopMsg struct{}

type AddStarMsg struct {
	star *github.GhStarV3
}

func GhStartFetch() tea.Msg {
	return GhstarsStartMsg{}
}

func GhStopFetch() tea.Msg {
	return GhstarsStopMsg{}
}

func Ghfetch(p *tea.Program, username string, usecache bool) {
	envErr := godotenv.Load()
	if envErr != nil {
		log.Fatalf("Error loading .env file")
	}
	token := os.Getenv("GITHUB_TOKEN")
	gh := github.New(token)
	gh.UseCache(usecache)
	for res := range gh.GetStars(username) {
		star, err := res.Unwrap()
		if err != nil {
			log.Fatalf("Got error: %s", err)
		}
		p.Send(AddStarMsg{star: star})
	}

	p.Send(GhStopFetch())
}
