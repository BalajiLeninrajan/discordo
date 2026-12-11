package composer

import (
	"bytes"
	"regexp"
	"slices"

	"github.com/ayn2op/arikawa/v3/discord"
	md "github.com/ayn2op/arikawa/v3/markdown"
	"github.com/ayn2op/discordo/internal/ui/emojis"
	"github.com/yuin/goldmark/v2/ast"
)

var emojiRegex = regexp.MustCompile(`<(a?):(\w+):(\d+)>`)

// linkEmojis returns source with each custom emoji outside of code that the user cannot send in channel as itself replaced by a link to its image.
func (m Model) linkEmojis(channel *discord.Channel, source []byte) []byte {
	matches := emojiRegex.FindAllSubmatchIndex(source, -1)
	if len(matches) == 0 {
		return source
	}

	native := emojis.Native(m.state, channel.GuildID)
	code := codeRanges(source)
	var linked []byte
	for _, match := range slices.Backward(matches) {
		start, stop := match[0], match[1]
		if slices.ContainsFunc(code, func(r [2]int) bool { return start < r[1] && r[0] < stop }) {
			continue
		}

		id, err := discord.ParseSnowflake(string(source[match[6]:match[7]]))
		if err != nil || native[discord.EmojiID(id)] {
			continue
		}

		if linked == nil {
			linked = bytes.Clone(source)
		}
		emoji := discord.Emoji{ID: discord.EmojiID(id), Name: string(source[match[4]:match[5]]), Animated: match[3] > match[2]}
		linked = slices.Replace(linked, start, stop, []byte(emojis.Link(emoji))...)
	}

	if linked == nil {
		return source
	}
	return linked
}

// codeRanges returns the ranges of source that are code, where emojis are text.
func codeRanges(source []byte) [][2]int {
	var (
		ranges [][2]int
		inCode bool
	)

	_ = ast.Walk(md.Parse(source), func(node ast.Node, enter bool) (ast.WalkStatus, error) {
		if block, ok := node.(*ast.CodeBlock); ok && enter {
			for _, line := range block.Value.Segments() {
				ranges = append(ranges, [2]int{line.Start, line.Stop})
			}
			return ast.WalkSkipChildren, nil
		}

		if isCode(node) {
			inCode = enter
		}

		if text, ok := node.(*ast.Text); ok && enter && inCode && !text.Value.IsOwned() {
			index := text.Value.Index()
			ranges = append(ranges, [2]int{index.Start, index.Stop})
		}

		return ast.WalkContinue, nil
	})

	return ranges
}
