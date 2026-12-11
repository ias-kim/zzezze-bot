package features

import (
	"log"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/bwmarrin/discordgo"

	"zzezze-bot/config"
	"zzezze-bot/settle"
	"zzezze-bot/voice"
)

// Settle 은 "정산 84000 @철수 @영희"에 1인당 금액을 답한다. 쓴 사람이 결제자다.
// 직접 부른 것이라 쿨다운이 없고, 상태를 남기지 않는다(ADR 0006).
type Settle struct {
	Pick voice.Picker
}

func NewSettle() *Settle { return &Settle{Pick: rand.IntN} }

// Decide 는 답할지와 답할 내용을 정한다.
// 인원은 본문의 멘션으로 센다. m.Mentions 에는 답장 상대도 자동으로 들어오므로 봇인지 볼 때만 쓴다.
func (st *Settle) Decide(m *discordgo.MessageCreate) (string, bool) {
	if m.Author == nil || m.Author.Bot || !config.Enabled(m.ChannelID, config.Settle) {
		return "", false
	}
	req, status := settle.Parse(m.Content)
	if status == settle.Ignore {
		return "", false
	}
	cfg, _ := config.Lookup(m.ChannelID)
	usage := voice.Say(voice.SettleUsage, cfg.Tone, st.Pick)
	if status == settle.Usage {
		return usage, true
	}

	senders := settle.Senders(m.Author.ID, req.Mentions, func(id string) bool {
		for _, u := range m.Mentions {
			if u.ID == id {
				return u.Bot
			}
		}
		return false
	})
	n := len(senders) + 1
	each, exact, err := settle.Split(req.Total, n)
	if err != nil {
		return usage, true
	}

	from := make([]string, len(senders))
	for i, id := range senders {
		from[i] = mention(id)
	}
	text := voice.Say(voice.SettleResult, cfg.Tone, st.Pick,
		"{total}", settle.Comma(req.Total),
		"{n}", strconv.Itoa(n),
		"{each}", settle.Comma(each),
		"{from}", strings.Join(from, ", "),
		"{to}", mention(m.Author.ID),
	)
	if !exact {
		text += "\n" + voice.Say(voice.SettleRemainder, cfg.Tone, st.Pick)
	}
	return text, true
}

// Handle 은 MessageCreate 핸들러다. 원문에 답장으로 결과를 단다.
func (st *Settle) Handle(s *discordgo.Session, m *discordgo.MessageCreate) {
	text, ok := st.Decide(m)
	if !ok {
		return
	}
	if _, err := replyTo(s, m, text, nil); err != nil {
		log.Printf("정산 답장 실패 (channel=%s): %v", m.ChannelID, err)
	}
}
