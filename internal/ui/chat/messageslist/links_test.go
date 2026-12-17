package messageslist

import "testing"

func TestParseDiscordLink(t *testing.T) {
	tests := []struct {
		link string
		want OpenLinkMsg
		ok   bool
	}{
		{"https://discord.com/channels/1/2/3", OpenLinkMsg{ChannelID: 2, MessageID: 3}, true},
		{"https://discord.com/channels/1/2", OpenLinkMsg{ChannelID: 2}, true},
		{"https://discord.com/channels/@me/2/3", OpenLinkMsg{ChannelID: 2, MessageID: 3}, true},
		{"https://canary.discord.com/channels/1/2/3/", OpenLinkMsg{ChannelID: 2, MessageID: 3}, true},
		{"http://discordapp.com/channels/1/2", OpenLinkMsg{ChannelID: 2}, true},
		{"https://discord.com/channels/1", OpenLinkMsg{}, false},
		{"https://discord.com/channels/1/2/3/4", OpenLinkMsg{}, false},
		{"https://discord.com/channels/1/0", OpenLinkMsg{}, false},
		{"https://discord.com/channels/me/2", OpenLinkMsg{}, false},
		{"https://discord.com/channels/1/2/x", OpenLinkMsg{}, false},
		{"https://discord.com/invite/abc", OpenLinkMsg{}, false},
		{"https://example.com/channels/1/2/3", OpenLinkMsg{}, false},
		{"https://cdn.discordapp.com/channels/1/2/3", OpenLinkMsg{}, false},
		{"discord://discord.com/channels/1/2/3", OpenLinkMsg{}, false},
	}
	for _, test := range tests {
		got, ok := parseDiscordLink(test.link)
		if got != test.want || ok != test.ok {
			t.Errorf("parseDiscordLink(%q) = %#v, %v; want %#v, %v", test.link, got, ok, test.want, test.ok)
		}
	}
}
