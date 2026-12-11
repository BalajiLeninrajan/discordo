package messageslist

import (
	"slices"

	"github.com/ayn2op/arikawa/v3/discord"
	md "github.com/ayn2op/arikawa/v3/markdown"
	"github.com/ayn2op/discordo/internal/ui/emojis"
	"github.com/yuin/goldmark/v2/ast"
)

// linkedEmojisToEmojis replaces the links in root to the images of custom emojis, as Vencord's FakeNitro sends them, with the emojis. source is what root was parsed from.
func linkedEmojisToEmojis(root ast.Node, source []byte) {
	var links []ast.Node
	var found []discord.Emoji
	_ = ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		var destination []byte
		switch link := node.(type) {
		case *ast.Link:
			destination = link.Destination.Bytes(source)
		case *ast.AutoLink:
			destination = link.Destination.Bytes(source)
		default:
			return ast.WalkContinue, nil
		}

		if emoji, ok := emojis.FromLink(string(destination)); ok {
			links, found = append(links, node), append(found, emoji)
		}
		return ast.WalkSkipChildren, nil
	})

	for i, link := range links {
		emoji := &md.Emoji{ID: found[i].ID.String(), Name: found[i].Name, GIF: found[i].Animated}
		emoji.Init(emoji)
		link.Parent().ReplaceChild(link, emoji)
	}
}

// embeds returns the embeds of message that are shown: none if embeds are off, and not the images of custom emojis drawn as the emojis.
func (m Model) embeds(message discord.Message) []discord.Embed {
	if !m.cfg.UI.MessagesList.Embeds.Enabled {
		return nil
	}
	if !m.cfg.FakeNitro.TransformEmojis {
		return message.Embeds
	}

	return slices.DeleteFunc(slices.Clone(message.Embeds), func(embed discord.Embed) bool {
		_, ok := emojis.FromLink(embed.URL)
		return ok
	})
}
