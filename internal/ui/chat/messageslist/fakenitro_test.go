package messageslist

import (
	"slices"
	"testing"

	"github.com/ayn2op/arikawa/v3/discord"
	md "github.com/ayn2op/arikawa/v3/markdown"
	"github.com/yuin/goldmark/v2/ast"
)

func TestModelParseLinkedEmojis(t *testing.T) {
	const content = "hi [cat](https://cdn.discordapp.com/emojis/1.webp?size=48&name=cat) https://cdn.discordapp.com/emojis/2.gif?size=48&name=dance [site](https://example.com)"
	emojisIn := func(root ast.Node) []string {
		var names []string
		_ = ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
			if emoji, ok := node.(*md.Emoji); ok && entering {
				names = append(names, emoji.ID+":"+emoji.Name)
			}
			return ast.WalkContinue, nil
		})
		return names
	}

	ml := newTestModel(t, testConfig(t))
	message := discord.Message{Content: content}
	if got, want := emojisIn(ml.parse(message)), []string{"1:cat", "2:dance"}; !slices.Equal(got, want) {
		t.Errorf("got emojis %v, want %v", got, want)
	}
	if got, want := ml.messageURLs(message, ml.parse(message)), []string{"https://example.com"}; !slices.Equal(got, want) {
		t.Errorf("got links %q, want %q", got, want)
	}

	ml.cfg.FakeNitro.TransformEmojis = false
	if got := emojisIn(ml.parse(message)); len(got) != 0 {
		t.Errorf("got emojis %v with the transform off, want none", got)
	}
}

func TestModelEmbedsOfLinkedEmojis(t *testing.T) {
	ml := newTestModel(t, testConfig(t))
	emoji := discord.Embed{Type: discord.ImageEmbed, URL: "https://cdn.discordapp.com/emojis/1.webp?size=48&name=cat"}
	other := discord.Embed{Type: discord.ImageEmbed, URL: "https://example.com/cat.png"}
	message := discord.Message{Embeds: []discord.Embed{emoji, other}}

	if got := ml.embeds(message); len(got) != 1 || got[0].URL != other.URL {
		t.Errorf("got embeds %v, want only %v", got, other)
	}

	ml.cfg.FakeNitro.TransformEmojis = false
	if got := ml.embeds(message); len(got) != 2 {
		t.Errorf("got embeds %v with the transform off, want both", got)
	}
}
