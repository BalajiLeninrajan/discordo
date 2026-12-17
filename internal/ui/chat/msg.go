package chat

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/arikawa/v3/gateway"
	"github.com/ayn2op/arikawa/v3/utils/ws"
	"github.com/ayn2op/discordo/internal/ui"
	"github.com/ayn2op/discordo/internal/ui/chat/composer"
	"github.com/ayn2op/discordo/internal/ui/chat/guildstree"
	"github.com/ayn2op/discordo/internal/ui/chat/messageslist"
	"github.com/ayn2op/discordo/internal/ui/chat/messagesearch"
	"github.com/ayn2op/discordo/internal/ui/chat/reactionspicker"
	"github.com/ayn2op/ningen/v3"
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/cmd"
)

// closeCodeAuthenticationFailed is the close code of the gateway for a token it rejects.
const closeCodeAuthenticationFailed = 4004

func openState(state *ningen.State) tview.Cmd {
	return cmd.Task(func() tview.Msg {
		err := state.Open(context.Background())
		if err == nil {
			return nil
		}

		slog.Error("failed to open chat state", "err", err)
		// A rejected token never works again, so say so over the login.
		if !isAuthenticationFailed(err) {
			return nil
		}

		return LogoutMsg{Err: err}
	})
}

func isAuthenticationFailed(err error) bool {
	event, ok := errors.AsType[*ws.CloseEvent](err)
	return ok && event.Code == closeCodeAuthenticationFailed
}

// closeState closes the session, if any, before sending next, so that next comes after the session is gone.
func closeState(state *ningen.State, next tview.Msg) tview.Cmd {
	return cmd.Task(func() tview.Msg {
		if state != nil {
			if err := state.Close(); err != nil {
				slog.Error("failed to close the session", "err", err)
			}
		}
		return next
	})
}

func listen(events <-chan gateway.Event) tview.Cmd {
	return cmd.Task(func() tview.Msg {
		return <-events
	})
}

// LogoutMsg asks for the login screen, with Err, if set, as why the session ended.
type LogoutMsg struct{ Err error }

type (
	QuitMsg        struct{}
	StateClosedMsg struct{}
)

func (m *Model) setSelectedChannel(channel *discord.Channel) tview.Cmd {
	m.selectedChannel = channel
	m.composer.SetChannel(channel)
	cmd := m.membersTree.SetChannel(channel)
	if !m.canFocus(m.focused) {
		m.focused = paneMessagesList
	}
	return cmd
}

func (m *Model) navigateToChannel(channelID discord.ChannelID) tview.Cmd {
	m.closePicker()
	var cmd tview.Cmd
	m.guildsTree, cmd = m.guildsTree.Update(guildstree.NavigateMsg{ChannelID: channelID})
	return cmd
}

// openThread opens thread, such as a post of a forum, which the state may not have if it was not active or not joined.
func (m *Model) openThread(thread discord.Channel) tview.Cmd {
	if _, err := m.state.Cabinet.Channel(thread.ID); err != nil {
		if err := m.state.ChannelSet(&thread, false); err != nil {
			slog.Error("failed to add a thread to the state", "channel_id", thread.ID, "err", err)
			return nil
		}
	}
	return m.navigateToChannel(thread.ID)
}

// showSearchResult selects the message of a search result, opening its channel first if it is another.
// Without a valid message, it only opens the channel.
func (m *Model) showSearchResult(msg messagesearch.SelectedMsg) tview.Cmd {
	if m.selectedChannel != nil && m.selectedChannel.ID == msg.ChannelID {
		if !msg.MessageID.IsValid() {
			return nil
		}
		return m.messagesList.JumpTo(msg.ChannelID, msg.MessageID)
	}
	m.pendingJump = msg
	if msg.Thread != nil {
		return m.openThread(*msg.Thread)
	}
	return m.navigateToChannel(msg.ChannelID)
}

// openLink shows the channel or message a Discord link points to, as a search result.
// It fetches the channel if the state lacks it, as it can for a thread.
func (m Model) openLink(link messageslist.OpenLinkMsg) tview.Cmd {
	return cmd.Task(func() tview.Msg {
		channel, err := m.state.Channel(link.ChannelID)
		if err != nil {
			return ui.ErrorDialog("open the Discord link", err)
		}
		selected := messagesearch.SelectedMsg{ChannelID: channel.ID, MessageID: link.MessageID}
		if channel.Type.IsThread() {
			selected.Thread = channel
		}
		return selected
	})
}

// paneMsg is what a pane's widget made of a mouse message within it. A left mouse button press also focuses the pane.
type paneMsg struct {
	pane  pane
	msg   tview.Msg
	focus bool
}

// typingExpiredMsg ends a user's typing indicator unless they typed again and extended it.
type typingExpiredMsg struct {
	userID discord.UserID
}

// addTyper shows userID as typing and returns a command that ends it after the typing duration.
func (m Model) addTyper(userID discord.UserID) tview.Cmd {
	m.typers[userID] = time.Now().Add(composer.TypingDuration)
	return cmd.Task(func() tview.Msg {
		time.Sleep(composer.TypingDuration)
		return typingExpiredMsg{userID}
	})
}

// react reacts as msg asks. The reaction is shown once the gateway reports it.
func (m Model) react(msg reactionspicker.SelectedMsg) tview.Cmd {
	return cmd.Task(func() tview.Msg {
		if err := m.state.React(msg.ChannelID, msg.MessageID, msg.Emoji); err != nil {
			slog.Error("failed to react", "channel_id", msg.ChannelID, "message_id", msg.MessageID, "emoji", msg.Emoji, "err", err)
		}
		return nil
	})
}
