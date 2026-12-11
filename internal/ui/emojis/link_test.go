package emojis

import (
	"testing"

	"github.com/ayn2op/arikawa/v3/discord"
)

func TestLink(t *testing.T) {
	for _, test := range []struct {
		emoji discord.Emoji
		want  string
	}{
		{discord.Emoji{ID: 1, Name: "cat"}, "[cat](https://cdn.discordapp.com/emojis/1.webp?name=cat&size=48)"},
		{discord.Emoji{ID: 2, Name: "dance", Animated: true}, "[dance](https://cdn.discordapp.com/emojis/2.gif?name=dance&size=48)"},
	} {
		if got := Link(test.emoji); got != test.want {
			t.Errorf("Link(%v) = %q, want %q", test.emoji, got, test.want)
		}
	}
}

func TestFromLink(t *testing.T) {
	for _, test := range []struct {
		url  string
		want discord.Emoji
		ok   bool
	}{
		{"https://cdn.discordapp.com/emojis/1.webp?size=48&name=cat", discord.Emoji{ID: 1, Name: "cat"}, true},
		{"https://cdn.discordapp.com/emojis/2.gif?size=48&name=dance", discord.Emoji{ID: 2, Name: "dance", Animated: true}, true},
		{"https://cdn.discordapp.com/emojis/3.webp?size=48&animated=true&name=spin", discord.Emoji{ID: 3, Name: "spin", Animated: true}, true},
		{"https://media.discordapp.net/emojis/4.png", discord.Emoji{ID: 4, Name: "emoji"}, true},
		{"https://example.com/emojis/5.png?name=fake", discord.Emoji{}, false},
		{"https://cdn.discordapp.com/attachments/6/7/cat.png", discord.Emoji{}, false},
		{"https://cdn.discordapp.com/emojis/8.jpg", discord.Emoji{}, false},
	} {
		got, ok := FromLink(test.url)
		if got.ID != test.want.ID || got.Name != test.want.Name || got.Animated != test.want.Animated || ok != test.ok {
			t.Errorf("FromLink(%q) = %v, %v, want %v, %v", test.url, got, ok, test.want, test.ok)
		}
	}

	link := Link(discord.Emoji{ID: 9, Name: "round_trip", Animated: true})
	if got, ok := FromLink(link[len("[round_trip](") : len(link)-1]); !ok || got.ID != 9 || got.Name != "round_trip" || !got.Animated {
		t.Errorf("FromLink(Link) = %v, %v, want the emoji back", got, ok)
	}
}
