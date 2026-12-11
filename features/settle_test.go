package features

import (
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"

	"zzezze-bot/config"
	"zzezze-bot/voice"
)

func settleMsg(channel, author, content string, mentions ...*discordgo.User) *discordgo.MessageCreate {
	return &discordgo.MessageCreate{Message: &discordgo.Message{
		ChannelID: channel, Content: content, Mentions: mentions, Author: &discordgo.User{ID: author},
	}}
}

func TestSettleDecide_결과(t *testing.T) {
	for ch, cfg := range config.Channels {
		st := &Settle{Pick: pickFirst}
		got, ok := st.Decide(settleMsg(ch, "9", "정산 84000 <@1> <@2> <@3>"))
		if !ok {
			t.Fatalf("%s: 반응하지 않았다", cfg.Name)
		}
		for _, want := range []string{"84,000", "4명", "21,000", "<@1>", "<@2>", "<@3>", "→ <@9>"} {
			if !strings.Contains(got, want) {
				t.Errorf("%s: 결과에 %q 가 없다: %q", cfg.Name, want, got)
			}
		}
		if strings.ContainsAny(got, "{}") {
			t.Errorf("%s: 치환 안 된 자리가 남았다: %q", cfg.Name, got)
		}
		if strings.Contains(got, voice.Say(voice.SettleRemainder, cfg.Tone, pickFirst)) {
			t.Errorf("%s: 나누어떨어지는데 끝자리 안내가 붙었다: %q", cfg.Name, got)
		}
	}
}

func TestSettleDecide_나누어떨어지지_않으면_안내(t *testing.T) {
	ch := nudgeChannel(t, true)
	cfg, _ := config.Lookup(ch)
	got, ok := (&Settle{Pick: pickFirst}).Decide(settleMsg(ch, "9", "정산 10000 <@1> <@2>"))
	if !ok || !strings.Contains(got, "3,330") || !strings.Contains(got, voice.Say(voice.SettleRemainder, cfg.Tone, pickFirst)) {
		t.Errorf("Decide = (%q, %v)", got, ok)
	}
}

func TestSettleDecide_사용법(t *testing.T) {
	ch := nudgeChannel(t, true)
	cfg, _ := config.Lookup(ch)
	usage := voice.Say(voice.SettleUsage, cfg.Tone, pickFirst)
	bot := &discordgo.User{ID: "77", Bot: true}
	for name, m := range map[string]*discordgo.MessageCreate{
		"인원 없음":   settleMsg(ch, "9", "정산 84000"),
		"자기 자신뿐":  settleMsg(ch, "9", "정산 84000 <@9>"),
		"봇뿐":      settleMsg(ch, "9", "정산 84000 <@77>", bot),
		"너무 적은 돈": settleMsg(ch, "9", "정산 10 <@1>"),
		// 답장하면 본문에 없는 상대가 Mentions 에 들어온다. 인원으로 세지 않는다.
		"답장 자동 멘션": settleMsg(ch, "9", "정산 84000", &discordgo.User{ID: "1"}),
	} {
		if got, ok := (&Settle{Pick: pickFirst}).Decide(m); !ok || got != usage {
			t.Errorf("%s: Decide = (%q, %v), want 사용법", name, got, ok)
		}
	}
}

func TestSettleDecide_무시(t *testing.T) {
	ch := nudgeChannel(t, true)
	fromBot := settleMsg(ch, "9", "정산 84000 <@1>")
	fromBot.Author.Bot = true
	noAuthor := settleMsg(ch, "9", "정산 84000 <@1>")
	noAuthor.Author = nil
	for name, m := range map[string]*discordgo.MessageCreate{
		"봇 메시지":     fromBot,
		"작성자 없음":    noAuthor,
		"등록 안 된 채널": settleMsg("0", "9", "정산 84000 <@1>"),
		"평범한 말":     settleMsg(ch, "9", "정산 언제 하지"),
	} {
		if got, ok := (&Settle{Pick: pickFirst}).Decide(m); ok {
			t.Errorf("%s: Decide = (%q, true), want 무시", name, got)
		}
	}
}
