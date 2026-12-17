package channelspicker

import (
	"slices"
	"testing"

	"github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/arikawa/v3/state"
	"github.com/ayn2op/arikawa/v3/state/store/defaultstore"
	"github.com/ayn2op/ningen/v3"
)

func TestAliases(t *testing.T) {
	s := ningen.FromState(state.NewWithStore("", defaultstore.New()))
	recipient := discord.User{ID: 2, Username: "anduwould2foracheck", DisplayName: "Andu"}
	guilds := []discord.Guild{{ID: 10}, {ID: 11}, {ID: 12}, {ID: 13}}
	for guildID, nick := range map[discord.GuildID]string{10: "tochi", 11: "tochi", 12: "", 13: "toch"} {
		if err := s.MemberSet(guildID, &discord.Member{User: recipient, Nick: nick}, false); err != nil {
			t.Fatal(err)
		}
	}

	channel := discord.Channel{ID: 1, Type: discord.DirectMessage, DMRecipients: []discord.User{recipient}}
	got := aliases(s, guilds, channel, "Andu")
	slices.Sort(got)
	if want := []string{"anduwould2foracheck", "toch", "tochi"}; !slices.Equal(got, want) {
		t.Errorf("aliases = %q, want %q", got, want)
	}
}
