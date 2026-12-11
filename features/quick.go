package features

import (
	"errors"
	"log"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"zzezze-bot/config"
	"zzezze-bot/interactions"
	"zzezze-bot/session"
	"zzezze-bot/voice"
	"zzezze-bot/yacht"
)

// QuickJoinWindow 는 야추 판 참가 모집 시간이다. 참가해도 늘어나지 않는다(Touch 하지 않음).
const QuickJoinWindow = 60 * time.Second

const quickFeature = "quick"

// quickCall 은 야추를 하자고 부르는 말이다. "ㄱㄱ", "하자", "한판"은 문장 끝에 올 때만 받는다
// ("야추 하자고 했는데", "야추 ㄱㅅ", "야추겜 졌다" 제외).
var quickCall = regexp.MustCompile(`야추\s*(겜|게임)?\s*(한\s*[판번]\s*(더)?[\s~]*)?(할\s*(래|까|사람)|(ㄱ+|하자)[\s?？!~.ㅋㅎ]*$)|야추\s*(겜|게임)?\s*한\s*[판번]\s*(더)?[\s?？!~.ㅋㅎ]*$`)

func quickAsk(content string) bool { return quickCall.MatchString(content) }

// Quick 은 야추 판("야추겜 ㄱㄱ" → 모집 → 꼴찌 발표)의 디스코드 연결이다. Roll 과 Pick 은 테스트에서 바꾼다.
type Quick struct {
	reg  *session.Registry
	Roll func() int // 1~6
	Pick voice.Picker
}

func NewQuick(reg *session.Registry) *Quick {
	return &Quick{
		reg:  reg,
		Roll: func() int { return rand.IntN(6) + 1 },
		Pick: rand.IntN,
	}
}

// quickState 는 Registry 에 담기는 판 상태다. 바꾸는 곳은 session.Registry.Do 안뿐이다.
type quickState struct {
	channelID string
	tone      config.Tone
	header    string   // 모집 시작 때 고른 YachtOpen 대사(참가할 때마다 바뀌지 않게 고정)
	players   []string // 참가 순서
	joined    []string // players 와 같은 순서의 참가 대사(역시 고정)
}

// closeInfo 는 종료 처리(W2)가 "봇 재시작" 안내를 달 채널과 말투를 얻는 데 쓴다.
func (st *quickState) closeInfo() (channelID string, tone config.Tone) {
	return st.channelID, st.tone
}

func (st *quickState) add(user string, pick voice.Picker) {
	st.players = append(st.players, user)
	st.joined = append(st.joined, voice.Say(voice.YachtJoined, st.tone, pick, "{user}", mention(user)))
}

// openScreen 은 모집 화면이다: 머리말 + 참가자별 참가 대사.
func (st *quickState) openScreen() string {
	return st.header + "\n" + strings.Join(st.joined, "\n")
}

// newQuickState 는 부른 사람을 첫 참가자로 넣은 판 상태를 만든다.
func newQuickState(channelID, user string, tone config.Tone, pick voice.Picker) *quickState {
	st := &quickState{channelID: channelID, tone: tone, header: voice.Say(voice.YachtOpen, tone, pick)}
	st.add(user, pick)
	return st
}

// quickStart 는 올린 모집 메시지를 판으로 등록한다. 첫 참가자가 다른 판에 있으면 ErrUserBusy 다.
func quickStart(reg *session.Registry, msgID string, st *quickState, onExpire func(string, any)) error {
	return reg.Start(msgID, session.Game{
		State:    st,
		Idle:     QuickJoinWindow,
		OnExpire: onExpire,
		Users:    slices.Clone(st.players),
	})
}

// quickJoin 은 참가자를 등록하고 갱신된 모집 화면을 돌려준다. 방치 타이머는 건드리지 않는다.
func quickJoin(reg *session.Registry, msgID, user string, pick voice.Picker) (string, error) {
	if err := reg.Join(msgID, user); err != nil {
		return "", err
	}
	var text string
	// 상태만 바꾸고 I/O 는 하지 않는다. Join 과 Do 사이에 판이 끝나면 ErrNotFound 다.
	err := reg.Do(msgID, func(state any) {
		st := state.(*quickState)
		st.add(user, pick)
		text = st.openScreen()
	})
	return text, err
}

// quickReject 는 join 실패 응답이다. 끝난 판이면 버튼도 끄고, 그 밖에는 누른 사람에게만 안내한다.
func quickReject(s *discordgo.Session, i *discordgo.InteractionCreate, err error, tone config.Tone, pick voice.Picker) {
	key := quickRejectKey(err)
	if key == voice.SessionExpired {
		expireButtons(s, i, voice.Say(key, tone, pick))
		return
	}
	replyEphemeral(s, i, voice.Say(key, tone, pick))
}

// quickRejectKey 는 join 실패를 누른 사람에게 보일 대사 키로 바꾼다.
func quickRejectKey(err error) voice.Key {
	switch {
	case errors.Is(err, session.ErrUserBusy),
		errors.Is(err, session.ErrAlreadyJoined),
		errors.Is(err, session.ErrExists):
		return voice.AlreadyInGame
	default: // ErrNotFound, ErrClosed 등: 끝났거나 닫힌 판
		return voice.SessionExpired
	}
}

// quickSettle 은 참가자로 주사위를 굴려 최종 화면 문자열을 만든다. 2명 미만이면 취소 문구다.
func quickSettle(players []string, tone config.Tone, roll func() int, pick voice.Picker) string {
	res, err := yacht.PlayQuick(players, roll, pick)
	if err != nil {
		if !errors.Is(err, yacht.ErrNotEnoughPlayers) {
			// 참가 등록이 중복을 막으므로 정상 흐름에서는 나오지 않는다. 그래도 판이 멈추지 않게 취소로 닫는다.
			log.Printf("야추 정산 실패: %v", err)
		}
		return voice.Say(voice.YachtCancel, tone, pick)
	}
	return quickResultText(res, tone, pick)
}

// quickResultText 는 라운드별 주사위·합계와 당첨자를 한 문자열로 그린다.
// 두 번째 라운드부터는 앞에 동점 문구를 한 줄 넣는다. ByPick(무작위 결정)은 따로 표시하지 않는다.
func quickResultText(res yacht.QuickResult, tone config.Tone, pick voice.Picker) string {
	var lines []string
	for i, round := range res.Rounds {
		if i > 0 {
			lines = append(lines, voice.Say(voice.YachtTie, tone, pick))
		}
		for _, r := range round.Rolls {
			var dice strings.Builder
			for _, d := range r.Dice {
				dice.WriteString(voice.Die(d))
			}
			lines = append(lines, mention(r.Player)+" "+dice.String()+" = "+strconv.Itoa(r.Sum))
		}
	}
	lines = append(lines, voice.Say(voice.YachtLoser, tone, pick, "{user}", mention(res.Loser)))
	return strings.Join(lines, "\n")
}

// quickJoinRow 는 모집 화면 버튼([참가])이다.
func quickJoinRow(tone config.Tone, pick voice.Picker) []discordgo.MessageComponent {
	id, err := interactions.Encode(interactions.ID{Feature: quickFeature, Action: "join"})
	if err != nil { // 상수 입력이라 일어나지 않는다
		log.Printf("quick:join custom_id 인코딩 실패: %v", err)
		return nil
	}
	return []discordgo.MessageComponent{
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{
				Label:    voice.Say(voice.JoinBtnLabel, tone, pick),
				Style:    discordgo.PrimaryButton,
				CustomID: id,
			},
		}},
	}
}

// Decide 는 이 메시지로 야추 판을 열지 판단한다. 직접 부른 것이라 쿨다운이 없다.
func (c *Quick) Decide(channelID string, fromBot bool, content string) bool {
	return !fromBot && !strings.HasPrefix(content, "/") && !strings.HasPrefix(content, "!") &&
		config.Enabled(channelID, config.Yacht) && quickAsk(content)
}

// Handle 은 MessageCreate 핸들러다. 모집 화면을 답장으로 올리고, 그 메시지 ID 로 판을 등록한다.
func (c *Quick) Handle(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author == nil || !c.Decide(m.ChannelID, m.Author.Bot, m.Content) {
		return
	}
	cfg, _ := config.Lookup(m.ChannelID)
	user := m.Author.ID
	if _, busy := c.reg.UserGame(user); busy {
		if _, err := replyTo(s, m, voice.Say(voice.AlreadyInGame, cfg.Tone, c.Pick), nil); err != nil {
			log.Printf("야추 거절 안내 실패 (channel=%s): %v", m.ChannelID, err)
		}
		return
	}
	st := newQuickState(m.ChannelID, user, cfg.Tone, c.Pick)
	msg, err := replyTo(s, m, st.openScreen(), quickJoinRow(cfg.Tone, c.Pick))
	if err != nil {
		log.Printf("야추 모집 게시 실패 (channel=%s): %v", m.ChannelID, err)
		return
	}
	// 올리는 사이 다른 판에 들어갔거나 봇이 종료 중이면 등록이 실패한다. 버튼만 남지 않게 닫는다.
	if err := quickStart(c.reg, msg.ID, st, c.settleOn(s)); err != nil {
		text := voice.Say(quickRejectKey(err), cfg.Tone, c.Pick)
		if err := editMessage(s, m.ChannelID, msg.ID, text, nil); err != nil {
			log.Printf("야추 모집 닫기 실패 (msg=%s): %v", msg.ID, err)
		}
	}
}

// settleOn 은 모집이 끝났을 때 결과를 그리는 만료 콜백이다.
// 타이머 고루틴에서 불리므로 라우터의 패닉 복구 밖이다. 여기서 따로 감싼다.
func (c *Quick) settleOn(s *discordgo.Session) func(string, any) {
	return func(msgID string, state any) {
		safeRun("quick settle", func() {
			st, ok := state.(*quickState)
			if !ok {
				log.Printf("야추 만료: 상태 타입이 다르다 (msg=%s)", msgID)
				return
			}
			text := quickSettle(st.players, st.tone, c.Roll, c.Pick)
			if err := editMessage(s, st.channelID, msgID, text, nil); err != nil {
				log.Printf("야추 결과 표시 실패 (msg=%s): %v", msgID, err)
			}
		})
	}
}

// HandleComponent 는 quick:join 버튼을 처리한다.
func (c *Quick) HandleComponent(s *discordgo.Session, i *discordgo.InteractionCreate, id interactions.ID) {
	if i.Message == nil {
		ackSilently(s, i)
		return
	}
	cfg, _ := config.Lookup(i.ChannelID)
	tone := cfg.Tone
	if tone == "" {
		tone = config.ToneMild
	}
	user := userID(i)

	switch id.Action {
	case "join":
		text, err := quickJoin(c.reg, i.Message.ID, user, c.Pick)
		if err != nil {
			quickReject(s, i, err, tone, c.Pick)
			return
		}
		updateMessage(s, i, text, quickJoinRow(tone, c.Pick))
	default:
		log.Printf("quick: 모르는 동작 %q", id.Action)
		ackSilently(s, i)
	}
}
