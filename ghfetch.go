package main

import (
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/tmshv/ghstars/github"
	"github.com/tmshv/ghstars/store"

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

func Ghfetch(p *tea.Program, username string, usecache bool, ss *store.StarStore, rescan bool) {
	envErr := godotenv.Load()
	if envErr != nil {
		log.Printf("Warning: could not load .env file: %s", envErr)
		p.Send(GhStopFetch())
		return
	}
	token := os.Getenv("GHSTARS_PAT")
	if token == "" {
		log.Printf("Warning: GHSTARS_PAT not set, skipping GitHub fetch")
		p.Send(GhStopFetch())
		return
	}

	var since time.Time
	if ss != nil && !rescan {
		t, err := ss.LatestStarredAt()
		if err == nil {
			since = t
		}
	}

	gh := github.New(token)
	gh.UseCache(usecache)
	for res := range gh.GetStarsSince(username, since) {
		star, err := res.Unwrap()
		if err != nil {
			log.Fatalf("Got error: %s", err)
		}
		if ss != nil {
			data, err := json.Marshal(star)
			if err == nil {
				_ = ss.Upsert(star.Repo.ID, star.StarredAt, data)
			}
		}
		p.Send(AddStarMsg{star: star})
	}

	p.Send(GhStopFetch())
}
