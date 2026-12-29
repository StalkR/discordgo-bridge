package bridge

import (
	"slices"
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestMessageContentIntent(t *testing.T) {
	b := NewBot("test")
	s, err := b.newSession()
	if err != nil {
		t.Fatal(err)
	}
	if s.Identify.Intents&discordgo.IntentMessageContent == 0 {
		t.Fatal("IntentMessageContent should be enabled")
	}
}

func TestHandleMessage(t *testing.T) {
	s, err := discordgo.New("Bot test")
	if err != nil {
		t.Fatal(err)
	}
	s.State.User = &discordgo.User{ID: "bot"}
	if err := s.State.GuildAdd(&discordgo.Guild{
		ID:       "guild",
		Channels: []*discordgo.Channel{{ID: "channel", GuildID: "guild"}},
	}); err != nil {
		t.Fatal(err)
	}

	photo := &discordgo.MessageAttachment{URL: "https://example.org/photo.jpg?ex=123&hm=456"}
	file := &discordgo.MessageAttachment{URL: "https://example.org/notes.txt"}
	padded := &discordgo.MessageAttachment{URL: "  https://example.org/notes.txt  "}
	for _, tc := range []struct {
		name        string
		channelID   string
		content     string
		attachments []*discordgo.MessageAttachment
		want        []string
	}{
		{"photo only", "channel", "", []*discordgo.MessageAttachment{photo}, []string{photo.URL}},
		{"caption and files", "channel", "Hi <@42>", []*discordgo.MessageAttachment{photo, file}, []string{"Hi @Bob", photo.URL, file.URL}},
		{"command", "channel", "!help", []*discordgo.MessageAttachment{file}, []string{"!help", file.URL}},
		{"missing URLs", "channel", "  ", []*discordgo.MessageAttachment{nil, {}, padded}, []string{file.URL}},
		{"uncached channel best effort", "uncached", "Hi <@42>", []*discordgo.MessageAttachment{photo}, []string{"Hi @Bob", photo.URL}},
		{"text only", "channel", "hello", nil, []string{"hello"}},
		{"empty", "channel", "  ", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			receive := func(nick, text string) {
				if nick != "Alice" {
					t.Errorf("nick = %q, want Alice", nick)
				}
				got = append(got, text)
			}
			b := NewBot("test")
			b.session = s
			b.users["user"] = "Alice"
			b.channelIDs = map[string]*Channel{
				"channel":  {receive: receive},
				"uncached": {receive: receive},
			}
			b.handleMessage(s, &discordgo.MessageCreate{Message: &discordgo.Message{
				GuildID:     "guild",
				ChannelID:   tc.channelID,
				Author:      &discordgo.User{ID: "user"},
				Content:     tc.content,
				Mentions:    []*discordgo.User{{ID: "42", Username: "Bob"}},
				Attachments: tc.attachments,
			}})
			if !slices.Equal(got, tc.want) {
				t.Errorf("received %q, want %q", got, tc.want)
			}
		})
	}
}
