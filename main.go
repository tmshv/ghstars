package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/tmshv/ghstars/github"
	"github.com/tmshv/ghstars/icons"
	"github.com/tmshv/ghstars/store"
)

//go:embed migrations
var migrationsFS embed.FS

type (
	errMsg error
)

type repoitem struct {
	url      string
	title    string
	desc     string
	tags     []string
	lang     string
	archived bool
}

func (i repoitem) URL() string         { return i.url }
func (i repoitem) Title() string       { return i.title }
func (i repoitem) Description() string { return i.desc }
func (i repoitem) FilterValue() string {
	var blocks []string
	blocks = append(blocks, i.url)
	blocks = append(blocks, i.desc)
	blocks = append(blocks, i.lang)
	blocks = append(blocks, i.tags...)
	return strings.Join(blocks, " ")
}

type model struct {
	username     string
	items        []repoitem
	showArchived bool
	textInput    textinput.Model
	list         list.Model
	keys         *listKeyMap
	err          error
	starStore    *store.StarStore
	rescan       bool
}

func (m *model) getItems() []list.Item {
	items := make([]list.Item, 0, len(m.items))
	for _, item := range m.items {
		if m.showArchived || !item.archived {
			items = append(items, item)
		}
	}
	return items
}

var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFDF5")).
			Background(lipgloss.Color("#25A065")).
			Padding(0, 1)

	docStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63"))
)

var (
	username string
	useCache bool
	dataDir  string
	rescan   bool
)

var (
	langIcon icons.LangIcon = icons.Nerd()
)

type listKeyMap struct {
	toggleShowArchived key.Binding
}

func newListKeyMap() *listKeyMap {
	return &listKeyMap{
		toggleShowArchived: key.NewBinding(
			key.WithKeys("a"),
			key.WithHelp("a", "show archived"),
		),
	}
}

func monthsPassed(t time.Time) int {
	return int(time.Since(t).Hours() / 24 / 30)
}

func OpenURL(url string) error {
	cmd := exec.Command("open", url) // Use "xdg-open" on Linux or "start" on Windows
	err := cmd.Start()
	if err != nil {
		return err
	}

	// Wait for the command to finish executing
	err = cmd.Wait()
	if err != nil {
		return err
	}

	return nil
}

func starToRepoItem(star *github.GhStarV3) repoitem {
	var upd string
	last := monthsPassed(star.Repo.UpdatedAt)
	if last == 0 {
		upd = "active"
	} else {
		upd = fmt.Sprintf("last %dm", last)
	}
	if star.Repo.Archived {
		upd = "archived"
	}
	desc := fmt.Sprintf("%s (%s; added %d; stars %d) \n %s",
		langIcon.Lang(star.Repo.Language),
		upd,
		monthsPassed(star.StarredAt),
		star.Repo.StargazersCount,
		star.Repo.Description,
	)
	return repoitem{
		url:      star.Repo.HTMLURL,
		title:    star.Repo.HTMLURL,
		desc:     desc,
		lang:     star.Repo.Language,
		tags:     star.Repo.Topics,
		archived: star.Repo.Archived,
	}
}

type localStarsMsg struct{ records []store.StarRecord }

func LoadLocalStarsCmd(ss *store.StarStore) tea.Cmd {
	return func() tea.Msg {
		records, err := ss.All()
		if err != nil {
			return errMsg(err)
		}
		return localStarsMsg{records: records}
	}
}

func initialModel(username string, ss *store.StarStore, rescanFlag bool) model {
	var style = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#7D56F4"))

	ti := textinput.New()
	ti.Placeholder = "Query"
	ti.TextStyle = style
	ti.PlaceholderStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#BABABA")).
		Background(lipgloss.Color("#7D56F4"))
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 20

	listKeys := newListKeyMap()

	listdelegate := list.NewDefaultDelegate()
	listdelegate.ShowDescription = true
	listdelegate.SetHeight(3)
	l := list.New([]list.Item{}, listdelegate, 0, 0)
	l.Title = fmt.Sprintf("%s's Stars", username)
	l.Styles.Title = titleStyle
	l.AdditionalFullHelpKeys = func() []key.Binding {
		return []key.Binding{
			listKeys.toggleShowArchived,
		}
	}

	return model{
		username:  username,
		textInput: ti,
		list:      l,
		keys:      listKeys,
		err:       nil,
		starStore: ss,
		rescan:    rescanFlag,
	}
}

func (m model) Init() tea.Cmd {
	cmds := []tea.Cmd{textinput.Blink, GhStartFetch}
	if m.starStore != nil && !m.rescan {
		cmds = append(cmds, LoadLocalStarsCmd(m.starStore))
	}
	return tea.Batch(cmds...)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Don't match any of the keys below if we're actively filtering.
		if m.list.FilterState() == list.Filtering {
			break
		}

		switch {
		case key.Matches(msg, m.keys.toggleShowArchived):
			m.showArchived = !m.showArchived
			cmd := m.list.SetItems(m.getItems())
			return m, cmd
		}

		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyEnter:
			val, ok := m.list.SelectedItem().(repoitem)
			if ok {
				err := OpenURL(val.URL())
				if err != nil {
					return m, tea.Quit
				}
			}
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)

	case AddStarMsg:
		i := starToRepoItem(msg.star)
		m.items = append(m.items, i)
		if m.showArchived || !i.archived {
			m.list.InsertItem(10000, i)
		}
		return m, nil

	case localStarsMsg:
		for _, rec := range msg.records {
			var star github.GhStarV3
			if err := json.Unmarshal(rec.Data, &star); err != nil {
				continue
			}
			i := starToRepoItem(&star)
			m.items = append(m.items, i)
			if m.showArchived || !i.archived {
				m.list.InsertItem(10000, i)
			}
		}
		return m, nil

	case GhstarsStartMsg:
		cmd := m.list.StartSpinner()
		return m, cmd

	case GhstarsStopMsg:
		m.list.StopSpinner()

	// We handle errors just like any other message
	case errMsg:
		m.err = msg
		return m, nil
	}

	m.textInput, cmd = m.textInput.Update(msg)
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) View() string {
	return m.list.View()
}

func parseCLI() *cobra.Command {
	var rootCmd = &cobra.Command{
		Use:   "ghstars",
		Short: "ghstars fetches and displays GitHub stars for a user",
		Long:  `ghstars is a CLI application that fetches and displays the GitHub stars for a specified user`,
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := dataDir
			if dir == "" {
				var err error
				dir, err = store.DefaultDBDir()
				if err != nil {
					return err
				}
			}
			dbPath, err := store.DBPath(username, dir)
			if err != nil {
				return err
			}
			db, err := store.Open(dbPath, migrationsFS)
			if err != nil {
				return fmt.Errorf("open db: %w", err)
			}
			defer db.Close()

			ss := store.NewStarStore(db)
			if rescan {
				_ = ss.Clear()
			}

			m := initialModel(username, ss, rescan)
			p := tea.NewProgram(m, tea.WithAltScreen())
			go Ghfetch(p, username, useCache, ss, rescan)
			_, err = p.Run()
			return err
		},
	}

	rootCmd.Flags().StringVarP(&username, "username", "u", "", "GitHub username to fetch stars for")
	rootCmd.MarkFlagRequired("username")

	rootCmd.Flags().BoolVarP(&useCache, "cache", "c", false, "Use cached data instead of fetching new data")
	rootCmd.Flags().StringVar(&dataDir, "data-dir", "", "Directory for DB file (default: ~/.config/ghstars)")
	rootCmd.Flags().BoolVar(&rescan, "rescan", false, "Ignore cached data and fetch all stars from scratch")

	return rootCmd
}

func main() {
	if len(os.Getenv("DEBUG")) > 0 {
		f, err := tea.LogToFile("debug.log", "debug")
		if err != nil {
			fmt.Println("fatal:", err)
			os.Exit(1)
		}
		defer f.Close()
	}

	rootCmd := parseCLI()
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
