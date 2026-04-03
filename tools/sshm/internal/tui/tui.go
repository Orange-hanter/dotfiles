package tui

import (
	"fmt"
	"strings"

	"github.com/Orange-hanter/dotfiles/tools/sshm/internal/config"
	sshutil "github.com/Orange-hanter/dotfiles/tools/sshm/internal/ssh"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ─── Styles ───────────────────────────────────────────────────────────────────

var (
	// Catppuccin Mocha palette
	crust   = lipgloss.Color("#181825")
	base    = lipgloss.Color("#1e1e2e")
	surface = lipgloss.Color("#313244")
	overlay = lipgloss.Color("#45475a")
	text    = lipgloss.Color("#cdd6f4")
	subtext = lipgloss.Color("#a6adc8")
	blue    = lipgloss.Color("#89b4fa")
	green   = lipgloss.Color("#a6e3a1")
	yellow  = lipgloss.Color("#f9e2af")
	red     = lipgloss.Color("#f38ba8")
	mauve   = lipgloss.Color("#cba6f7")
	pink    = lipgloss.Color("#f5c2e7")
	teal    = lipgloss.Color("#94e2d5")

	titleStyle = lipgloss.NewStyle().
			Background(mauve).
			Foreground(crust).
			Bold(true).
			Padding(0, 2)

	headerStyle = lipgloss.NewStyle().
			Foreground(blue).
			Bold(true)

	detailPanelStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(overlay).
				Padding(1, 2)

	labelStyle = lipgloss.NewStyle().
			Foreground(mauve).
			Bold(true)

	valueStyle = lipgloss.NewStyle().
			Foreground(text)

	dimStyle = lipgloss.NewStyle().
			Foreground(subtext)

	statusBarStyle = lipgloss.NewStyle().
			Background(surface).
			Foreground(subtext).
			Padding(0, 1)

	keyStyle = lipgloss.NewStyle().
			Foreground(pink).
			Bold(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(overlay)

	successStyle = lipgloss.NewStyle().Foreground(green)
	errorStyle   = lipgloss.NewStyle().Foreground(red)
	warningStyle = lipgloss.NewStyle().Foreground(yellow)
)

// ─── List item ────────────────────────────────────────────────────────────────

type accountItem struct {
	account *config.Account
}

func (i accountItem) Title() string {
	return i.account.Name
}

func (i accountItem) Description() string {
	user := i.account.Username
	if user == "" {
		user = "—"
	}
	return fmt.Sprintf("%s@%s", user, i.account.Host)
}

func (i accountItem) FilterValue() string {
	return i.account.Name + " " + i.account.Host + " " + i.account.Username
}

// ─── Key map ──────────────────────────────────────────────────────────────────

type keyMap struct {
	Connect  key.Binding
	CopyKey  key.Binding
	AddAgent key.Binding
	Delete   key.Binding
	Quit     key.Binding
	Help     key.Binding
}

var keys = keyMap{
	Connect: key.NewBinding(
		key.WithKeys("enter", "c"),
		key.WithHelp("enter/c", "connect"),
	),
	CopyKey: key.NewBinding(
		key.WithKeys("y"),
		key.WithHelp("y", "copy pub key"),
	),
	AddAgent: key.NewBinding(
		key.WithKeys("a"),
		key.WithHelp("a", "add to agent"),
	),
	Delete: key.NewBinding(
		key.WithKeys("d"),
		key.WithHelp("d", "delete"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	),
}

// ─── Messages ─────────────────────────────────────────────────────────────────

type statusMsg struct {
	text  string
	isErr bool
}

type connectMsg struct {
	account *config.Account
}

// ─── Model ────────────────────────────────────────────────────────────────────

type Model struct {
	list      list.Model
	cfg       *config.Config
	width     int
	height    int
	status    string
	statusErr bool
	quitting  bool
	// When set, the TUI exits and main connects via SSH.
	ConnectTarget *config.Account
}

func New(cfg *config.Config) *Model {
	items := make([]list.Item, len(cfg.Accounts))
	for i, a := range cfg.Accounts {
		items[i] = accountItem{account: a}
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.
		Foreground(blue).
		BorderLeftForeground(blue)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.
		Foreground(subtext).
		BorderLeftForeground(blue)

	l := list.New(items, delegate, 0, 0)
	l.Title = "SSH Manager"
	l.Styles.Title = titleStyle
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{keys.Connect, keys.CopyKey, keys.AddAgent, keys.Delete}
	}
	l.AdditionalFullHelpKeys = l.AdditionalShortHelpKeys

	return &Model{
		list: l,
		cfg:  cfg,
	}
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width  = msg.Width
		m.height = msg.Height
		listWidth := msg.Width * 2 / 5
		m.list.SetSize(listWidth, msg.Height-4)

	case statusMsg:
		m.status    = msg.text
		m.statusErr = msg.isErr

	case connectMsg:
		m.ConnectTarget = msg.account
		m.quitting = true
		return m, tea.Quit

	case tea.KeyMsg:
		// Don't handle keys if list is in filter mode
		if m.list.FilterState() == list.Filtering {
			break
		}

		switch {
		case key.Matches(msg, keys.Quit):
			m.quitting = true
			return m, tea.Quit

		case key.Matches(msg, keys.Connect):
			if item, ok := m.list.SelectedItem().(accountItem); ok {
				return m, func() tea.Msg {
					return connectMsg{account: item.account}
				}
			}

		case key.Matches(msg, keys.CopyKey):
			if item, ok := m.list.SelectedItem().(accountItem); ok {
				return m, m.copyPublicKey(item.account)
			}

		case key.Matches(msg, keys.AddAgent):
			if item, ok := m.list.SelectedItem().(accountItem); ok {
				return m, m.addToAgent(item.account)
			}

		case key.Matches(msg, keys.Delete):
			if item, ok := m.list.SelectedItem().(accountItem); ok {
				return m, m.deleteAccount(item.account.Name)
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	listWidth  := m.width * 2 / 5
	detailWidth := m.width - listWidth - 4

	listView   := m.list.View()
	detailView := m.renderDetail(detailWidth)

	main := lipgloss.JoinHorizontal(
		lipgloss.Top,
		listView,
		"  ",
		detailPanelStyle.Width(detailWidth).Render(detailView),
	)

	statusBar := m.renderStatusBar()

	return lipgloss.JoinVertical(lipgloss.Left, main, statusBar)
}

func (m *Model) renderDetail(width int) string {
	item, ok := m.list.SelectedItem().(accountItem)
	if !ok || len(m.cfg.Accounts) == 0 {
		return dimStyle.Render("No account selected.\n\nUse 'sshm add <name>' to add one.")
	}

	a := item.account

	fingerprint := ""
	if a.KeyPath != "" && sshutil.KeyExists(a.KeyPath) {
		fp, err := sshutil.Fingerprint(a.KeyPath)
		if err == nil {
			// Shorten fingerprint for display
			parts := strings.Fields(fp)
			if len(parts) >= 2 {
				fingerprint = parts[1]
			}
		}
	}

	var sb strings.Builder

	field := func(label, value string) {
		if value == "" {
			value = dimStyle.Render("—")
		}
		sb.WriteString(labelStyle.Render(label+":") + "  " + valueStyle.Render(value) + "\n")
	}

	sb.WriteString(headerStyle.Render("  "+a.Name) + "\n\n")

	if a.Description != "" {
		sb.WriteString(dimStyle.Render(a.Description) + "\n\n")
	}

	field("Host",     a.Host)
	field("User",     a.Username)
	port := "22"
	if a.Port != 0 && a.Port != 22 {
		port = fmt.Sprintf("%d", a.Port)
	}
	field("Port", port)
	field("Key",      a.KeyPath)
	field("Jump",     a.JumpHost)

	if fingerprint != "" {
		sb.WriteString("\n" + labelStyle.Render("Fingerprint:") + "\n")
		sb.WriteString(dimStyle.Render(fingerprint) + "\n")
	}

	if len(a.Tags) > 0 {
		sb.WriteString("\n" + labelStyle.Render("Tags:") + "  ")
		for i, t := range a.Tags {
			if i > 0 {
				sb.WriteString("  ")
			}
			sb.WriteString(lipgloss.NewStyle().
				Background(surface).
				Foreground(teal).
				Padding(0, 1).
				Render(t))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\n" + dimStyle.Render("SSH command:") + "\n")
	sb.WriteString(keyStyle.Render(sshutil.SSHCommand(a)) + "\n")

	sb.WriteString("\n" + helpStyle.Render(strings.Join([]string{
		keyStyle.Render("enter") + " connect",
		keyStyle.Render("y") + " copy key",
		keyStyle.Render("a") + " add to agent",
		keyStyle.Render("d") + " delete",
	}, "  ")) + "\n")

	return sb.String()
}

func (m *Model) renderStatusBar() string {
	status := m.status
	if status == "" {
		count := len(m.cfg.Accounts)
		status = dimStyle.Render(fmt.Sprintf("%d account(s)", count))
	} else if m.statusErr {
		status = errorStyle.Render("✗ " + status)
	} else {
		status = successStyle.Render("✓ " + status)
	}

	return statusBarStyle.
		Width(m.width).
		Render("  " + status + "  " + dimStyle.Render("  ?=help  q=quit"))
}

// ─── Commands ─────────────────────────────────────────────────────────────────

func (m *Model) copyPublicKey(a *config.Account) tea.Cmd {
	return func() tea.Msg {
		if a.KeyPath == "" {
			return statusMsg{"No key path configured", true}
		}
		pubKey, err := sshutil.ReadPublicKey(a.KeyPath)
		if err != nil {
			return statusMsg{err.Error(), true}
		}
		if err := copyToClipboard(pubKey); err != nil {
			// Fall back: just show the key in status
			return statusMsg{"Key: " + pubKey[:min(len(pubKey), 40)] + "...", false}
		}
		return statusMsg{"Public key copied to clipboard", false}
	}
}

func (m *Model) addToAgent(a *config.Account) tea.Cmd {
	return func() tea.Msg {
		if a.KeyPath == "" {
			return statusMsg{"No key path configured", true}
		}
		if err := sshutil.AddToAgent(a.KeyPath); err != nil {
			return statusMsg{"Failed to add key: " + err.Error(), true}
		}
		return statusMsg{"Key added to ssh-agent", false}
	}
}

func (m *Model) deleteAccount(name string) tea.Cmd {
	return func() tea.Msg {
		if err := m.cfg.Remove(name); err != nil {
			return statusMsg{err.Error(), true}
		}
		if err := m.cfg.Save(); err != nil {
			return statusMsg{err.Error(), true}
		}
		// Rebuild list items
		items := make([]list.Item, len(m.cfg.Accounts))
		for i, a := range m.cfg.Accounts {
			items[i] = accountItem{account: a}
		}
		m.list.SetItems(items)
		return statusMsg{"Account deleted", false}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Run starts the TUI and returns the account to connect to (if any).
func Run(cfg *config.Config) (*config.Account, error) {
	m := New(cfg)
	p := tea.NewProgram(m, tea.WithAltScreen())
	result, err := p.Run()
	if err != nil {
		return nil, err
	}
	if final, ok := result.(*Model); ok {
		return final.ConnectTarget, nil
	}
	return nil, nil
}
