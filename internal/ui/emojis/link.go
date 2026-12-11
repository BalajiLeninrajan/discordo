package emojis

import (
	"net/url"
	"regexp"
	"strconv"

	"github.com/ayn2op/arikawa/v3/discord"
)

// linkSize is the size in pixels of the image a link to a custom emoji asks for, as Vencord's FakeNitro sends it.
const linkSize = 48

// Link returns a masked link to the image of the custom emoji, which Discord shows as the image and clients with FakeNitro, this one included, draw as the emoji.
func Link(emoji discord.Emoji) string {
	ext := "webp"
	if emoji.Animated {
		ext = "gif"
	}

	query := url.Values{"size": {strconv.Itoa(linkSize)}, "name": {emoji.Name}}
	return "[" + emoji.Name + "](https://cdn.discordapp.com/emojis/" + emoji.ID.String() + "." + ext + "?" + query.Encode() + ")"
}

var linkPathRegex = regexp.MustCompile(`^/emojis/(\d+)\.(png|webp|gif)$`)

// FromLink returns the custom emoji whose image rawURL links to, and whether it links to one.
func FromLink(rawURL string) (discord.Emoji, bool) {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme != "https" || parsed.Host != "cdn.discordapp.com" && parsed.Host != "media.discordapp.net" {
		return discord.Emoji{}, false
	}

	match := linkPathRegex.FindStringSubmatch(parsed.Path)
	if match == nil {
		return discord.Emoji{}, false
	}

	id, err := discord.ParseSnowflake(match[1])
	if err != nil {
		return discord.Emoji{}, false
	}

	query := parsed.Query()
	name := query.Get("name")
	if name == "" {
		name = "emoji"
	}
	return discord.Emoji{ID: discord.EmojiID(id), Name: name, Animated: match[2] == "gif" || query.Get("animated") == "true"}, true
}
