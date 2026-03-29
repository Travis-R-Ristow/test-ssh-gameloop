package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/charmbracelet/bubbletea"
	gliderssh "github.com/gliderlabs/ssh"
	cryptossh "golang.org/x/crypto/ssh"
)

func loadHostKey(server *gliderssh.Server) {
	key, err := os.ReadFile("host_key")
	if err != nil {
		log.Fatal("missing ssh_host_key:", err)
	}

	signer, err := cryptossh.ParsePrivateKey(key)
	if err != nil {
		log.Fatal("invalid ssh_host_key:", err)
	}

	server.AddHostKey(signer)
}

type model struct {
	x int
	y int
}

func initialModel() model {
	return model{x: 10, y: 5}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit

		case "w", "up":
			if m.y > 0 {
				m.y--
			}
		case "s", "down":
			if m.y < 19 {
				m.y++
			}
		case "a", "left":
			if m.x > 0 {
				m.x--
			}
		case "d", "right":
			if m.x < 39 {
				m.x++
			}
		}
	}

	return m, nil
}

func (m model) View() string {
	var out strings.Builder

	for y := range 20 {
		for x := range 40 {
			if x == m.x && y == m.y {
				out.WriteString("@")
			} else {
				out.WriteString(".")
			}
		}
		out.WriteString("\n")
	}

	out.WriteString("\nWASD or arrows to move. ESC to exit.\n")
	return out.String()
}

func main() {
	server := &gliderssh.Server{
		Addr: ":2222",
		Handler: func(s gliderssh.Session) {
			_, windowChanges, isPty := s.Pty()
			if !isPty {
				fmt.Fprintln(s, "Terminal required")
				s.Exit(1)
				return
			}

			p := tea.NewProgram(
				initialModel(),
				tea.WithInput(s),
				tea.WithOutput(s),
				tea.WithAltScreen(),
			)

			go func() {
				for w := range windowChanges {
					p.Send(tea.WindowSizeMsg{Width: w.Width, Height: w.Height})
				}
			}()

			if _, err := p.Run(); err != nil {
				log.Printf("Bubble Tea error: %v", err)
			}
		},
	}

	loadHostKey(server)

	log.Println("SSH Bubble Tea server running on :2222")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
