package channelspicker

import (
	"log/slog"
	"strings"

	"github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/discordo/internal/config"
	"github.com/ayn2op/discordo/internal/ui"
	uipicker "github.com/ayn2op/discordo/internal/ui/picker"
	"github.com/ayn2op/ningen/v3"
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/picker"
	"github.com/ayn2op/tview/text"
)

type Model struct {
	uipicker.Model
	cfg *config.Config
}

func NewModel(cfg *config.Config) Model {
	return Model{Model: uipicker.NewModel(cfg, "Channels"), cfg: cfg}
}

func (m *Model) RefreshChannels(state *ningen.State) {
	var items picker.Items

	privateChannels, err := state.Cabinet.PrivateChannels()
	if err != nil {
		slog.Error("failed to get private channels from state", "err", err)
		return
	}

	guilds, err := state.Cabinet.Guilds()
	if err != nil {
		slog.Error("failed to get guilds from state", "err", err)
		return
	}

	ui.SortPrivateChannels(privateChannels)
	for _, channel := range privateChannels {
		item := m.channelItem(state, nil, channel)
		item.FilterText = strings.Join(append([]string{item.FilterText}, aliases(state, guilds, channel, item.FilterText)...), " ")
		items = append(items, item)
	}

	for _, guild := range guilds {
		channels, err := state.Cabinet.Channels(guild.ID)
		if err != nil {
			slog.Error("failed to get channels from state", "err", err, "guild_id", guild.ID)
			continue
		}

		for _, channel := range channels {
			items = append(items, m.channelItem(state, &guild, channel))
		}
	}

	m.SetItems(items)
}

func (m Model) channelItem(state *ningen.State, guild *discord.Guild, channel discord.Channel) picker.Item {
	name := ui.ChannelToString(channel, m.cfg.Icons, state)
	if guild != nil {
		name += " - " + guild.Name
	}
	return picker.Item{Content: text.New(name), FilterText: name, Reference: channel.ID}
}

// aliases returns the other names of the recipients of channel, a private channel shown as name:
// their usernames and display names, and their nicknames in the guilds whose members the state has.
func aliases(state *ningen.State, guilds []discord.Guild, channel discord.Channel, name string) []string {
	seen := map[string]struct{}{name: {}}
	var names []string
	add := func(name string) {
		if _, ok := seen[name]; name == "" || ok {
			return
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}

	for _, recipient := range channel.DMRecipients {
		add(recipient.Username)
		add(recipient.DisplayName)
		for _, guild := range guilds {
			// A member the state lacks may still have a nickname, which is not known.
			if member, err := state.Cabinet.Member(guild.ID, recipient.ID); err == nil {
				add(member.Nick)
			}
		}
	}
	return names
}

var _ tview.Model[Model] = Model{}

func (m Model) Update(msg tview.Msg) (Model, tview.Cmd) {
	var cmd tview.Cmd
	m.Model, cmd = m.Model.Update(msg)
	return m, cmd
}

// View shows the picker in a box titled Channels.
func (m Model) View() tview.Widget {
	return m.Model.View(func(item picker.Item) tview.Msg {
		channelID, ok := item.Reference.(discord.ChannelID)
		if !ok || !channelID.IsValid() {
			return nil
		}
		return SelectedMsg{ChannelID: channelID}
	}, CancelMsg{})
}
