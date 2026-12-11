package features

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"

	"zzezze-bot/config"
	"zzezze-bot/interactions"
	"zzezze-bot/session"
	"zzezze-bot/voice"
	"zzezze-bot/yacht"
)

var _ interface{ closeInfo() (string, config.Tone) } = (*quickState)(nil)

func quickFirst(n int) int { return 0 }

// quickOpen 은 Handle 이 메시지를 올린 뒤 하는 일(상태 만들기 → 등록)을 디스코드 없이 한다.
func quickOpen(reg *session.Registry, msgID, channelID, user string, tone config.Tone, pick voice.Picker, onExpire func(string, any)) (string, error) {
	st := newQuickState(channelID, user, tone, pick)
	return st.openScreen(), quickStart(reg, msgID, st, onExpire)
}

// quickSeq 는 주어진 눈을 순서대로 돌려주는 Roll 이다.
func quickSeq(vals ...int) func() int {
	i := 0
	return func() int {
		v := vals[i%len(vals)]
		i++
		return v
	}
}

func TestQuickJoinWindow(t *testing.T) {
	if QuickJoinWindow != 60*time.Second {
		t.Fatalf("QuickJoinWindow = %v, want 60s", QuickJoinWindow)
	}
}

func TestQuickOpen_첫참가자는_누른사람(t *testing.T) {
	reg := session.New()
	text, err := quickOpen(reg, "m1", "ch1", "u1", config.ToneFull, quickFirst, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, voice.Say(voice.YachtOpen, config.ToneFull, quickFirst)) {
		t.Errorf("모집 화면에 YachtOpen 대사가 없다: %q", text)
	}
	if !strings.Contains(text, mention("u1")) {
		t.Errorf("모집 화면에 참가자가 없다: %q", text)
	}
	if got, ok := reg.UserGame("u1"); !ok || got != "m1" {
		t.Errorf("UserGame = %q,%v", got, ok)
	}
	var st *quickState
	_ = reg.Do("m1", func(s any) { st = s.(*quickState) })
	ch, tone := st.closeInfo()
	if ch != "ch1" || tone != config.ToneFull {
		t.Errorf("closeInfo = %q,%q", ch, tone)
	}
}

func TestQuickOpen_다른판에_있으면_거절(t *testing.T) {
	reg := session.New()
	if err := reg.Start("other", session.Game{Idle: time.Minute, Users: []string{"u1"}}); err != nil {
		t.Fatal(err)
	}
	_, err := quickOpen(reg, "m1", "ch1", "u1", config.ToneMild, quickFirst, nil)
	if !errors.Is(err, session.ErrUserBusy) {
		t.Fatalf("err = %v, want ErrUserBusy", err)
	}
	if k := quickRejectKey(err); k != voice.AlreadyInGame {
		t.Errorf("reject key = %v", k)
	}
}

func TestQuickOpen_이미_판인_메시지(t *testing.T) {
	reg := session.New()
	if _, err := quickOpen(reg, "m1", "ch1", "u1", config.ToneMild, quickFirst, nil); err != nil {
		t.Fatal(err)
	}
	_, err := quickOpen(reg, "m1", "ch1", "u2", config.ToneMild, quickFirst, nil)
	if !errors.Is(err, session.ErrExists) {
		t.Fatalf("err = %v, want ErrExists", err)
	}
	if k := quickRejectKey(err); k != voice.AlreadyInGame {
		t.Errorf("reject key = %v", k)
	}
	if _, ok := reg.UserGame("u2"); ok {
		t.Error("거절된 유저가 등록됐다")
	}
}

func TestQuickJoin(t *testing.T) {
	reg := session.New()
	if _, err := quickOpen(reg, "m1", "ch1", "u1", config.ToneFull, quickFirst, nil); err != nil {
		t.Fatal(err)
	}
	text, err := quickJoin(reg, "m1", "u2", quickFirst)
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []string{"u1", "u2"} {
		if !strings.Contains(text, mention(u)) {
			t.Errorf("화면에 %s 가 없다: %q", u, text)
		}
	}
	if strings.Index(text, mention("u1")) > strings.Index(text, mention("u2")) {
		t.Errorf("참가 순서가 아니다: %q", text)
	}
	var players []string
	_ = reg.Do("m1", func(s any) { players = append(players, s.(*quickState).players...) })
	if len(players) != 2 || players[0] != "u1" || players[1] != "u2" {
		t.Errorf("players = %v", players)
	}
}

func TestQuickJoin_에러_매핑(t *testing.T) {
	reg := session.New()
	if _, err := quickOpen(reg, "m1", "ch1", "u1", config.ToneMild, quickFirst, nil); err != nil {
		t.Fatal(err)
	}
	if err := reg.Start("other", session.Game{Idle: time.Minute, Users: []string{"u3"}}); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, msg, user string
		wantErr         error
		wantKey         voice.Key
	}{
		{"만료", "none", "u2", session.ErrNotFound, voice.SessionExpired},
		{"중복", "m1", "u1", session.ErrAlreadyJoined, voice.AlreadyInGame},
		{"다른 판", "m1", "u3", session.ErrUserBusy, voice.AlreadyInGame},
	}
	for _, c := range cases {
		_, err := quickJoin(reg, c.msg, c.user, quickFirst)
		if !errors.Is(err, c.wantErr) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.wantErr)
		}
		if k := quickRejectKey(err); k != c.wantKey {
			t.Errorf("%s: key = %v, want %v", c.name, k, c.wantKey)
		}
	}
	var n int
	_ = reg.Do("m1", func(s any) { n = len(s.(*quickState).players) })
	if n != 1 {
		t.Errorf("거절 뒤 참가자 수 = %d, want 1", n)
	}
}

func TestQuickResultText_재굴림없음(t *testing.T) {
	res := yacht.QuickResult{
		Rounds: []yacht.Round{{Rolls: []yacht.PlayerRoll{
			{Player: "a", Dice: [5]int{1, 2, 3, 4, 5}, Sum: 15},
			{Player: "b", Dice: [5]int{6, 6, 6, 6, 6}, Sum: 30},
		}}},
		Loser: "a",
	}
	text := quickResultText(res, config.ToneFull, quickFirst)
	lines := strings.Split(text, "\n")
	if len(lines) != 3 {
		t.Fatalf("줄 수 = %d, want 3 (참가자 2 + 당첨): %q", len(lines), text)
	}
	wantA := mention("a") + " " + voice.Die(1) + voice.Die(2) + voice.Die(3) + voice.Die(4) + voice.Die(5) + " = 15"
	if lines[0] != wantA {
		t.Errorf("line0 = %q, want %q", lines[0], wantA)
	}
	if !strings.HasSuffix(lines[1], " = 30") || !strings.HasPrefix(lines[1], mention("b")) {
		t.Errorf("line1 = %q", lines[1])
	}
	wantLoser := voice.Say(voice.YachtLoser, config.ToneFull, quickFirst, "{user}", mention("a"))
	if lines[2] != wantLoser {
		t.Errorf("line2 = %q, want %q", lines[2], wantLoser)
	}
	tie := voice.Say(voice.YachtTie, config.ToneFull, quickFirst)
	if strings.Contains(text, tie) {
		t.Error("첫 라운드에는 동점 문구가 없어야 한다")
	}
}

func TestQuickResultText_재굴림_라운드는_동점문구가_앞에(t *testing.T) {
	res := yacht.QuickResult{
		Rounds: []yacht.Round{
			{Rolls: []yacht.PlayerRoll{
				{Player: "a", Dice: [5]int{1, 1, 1, 1, 1}, Sum: 5},
				{Player: "b", Dice: [5]int{1, 1, 1, 1, 1}, Sum: 5},
				{Player: "c", Dice: [5]int{6, 6, 6, 6, 6}, Sum: 30},
			}},
			{Rolls: []yacht.PlayerRoll{
				{Player: "a", Dice: [5]int{2, 2, 2, 2, 2}, Sum: 10},
				{Player: "b", Dice: [5]int{3, 3, 3, 3, 3}, Sum: 15},
			}},
		},
		Loser: "a",
	}
	text := quickResultText(res, config.ToneMild, quickFirst)
	lines := strings.Split(text, "\n")
	// 3 + (동점 1 + 2) + 당첨 1
	if len(lines) != 7 {
		t.Fatalf("줄 수 = %d, want 7: %q", len(lines), text)
	}
	tie := voice.Say(voice.YachtTie, config.ToneMild, quickFirst)
	if lines[3] != tie {
		t.Errorf("line3 = %q, want 동점 문구 %q", lines[3], tie)
	}
	if !strings.HasPrefix(lines[4], mention("a")) || !strings.HasPrefix(lines[5], mention("b")) {
		t.Errorf("재굴림 라운드 줄이 이상하다: %q", lines[4:6])
	}
	if strings.Count(text, tie) != 1 {
		t.Errorf("동점 문구 횟수 = %d, want 1", strings.Count(text, tie))
	}
}

func TestQuickSettle_2명미만은_취소(t *testing.T) {
	got := quickSettle([]string{"a"}, config.ToneFull, quickSeq(3), quickFirst)
	want := voice.Say(voice.YachtCancel, config.ToneFull, quickFirst)
	if got != want {
		t.Errorf("settle = %q, want %q", got, want)
	}
}

func TestQuickSettle_정상(t *testing.T) {
	// a 는 1 만, b 는 6 만 나오는 Roll: 호출 순서 a×5, b×5
	roll := quickSeq(1, 1, 1, 1, 1, 6, 6, 6, 6, 6)
	got := quickSettle([]string{"a", "b"}, config.ToneMild, roll, quickFirst)
	if !strings.Contains(got, voice.Say(voice.YachtLoser, config.ToneMild, quickFirst, "{user}", mention("a"))) {
		t.Errorf("a 가 당첨이어야 한다: %q", got)
	}
}

func TestQuickJoinRow(t *testing.T) {
	row := quickJoinRow(config.ToneFull, quickFirst)
	if len(row) != 1 {
		t.Fatalf("row 수 = %d", len(row))
	}
	ar, ok := row[0].(discordgo.ActionsRow)
	if !ok || len(ar.Components) != 1 {
		t.Fatalf("row = %#v", row[0])
	}
	btn, ok := ar.Components[0].(discordgo.Button)
	if !ok {
		t.Fatalf("component = %#v", ar.Components[0])
	}
	id, err := interactions.Decode(btn.CustomID)
	if err != nil || id.Feature != "quick" || id.Action != "join" {
		t.Errorf("custom_id = %q (%v)", btn.CustomID, err)
	}
	if btn.Label != voice.Say(voice.JoinBtnLabel, config.ToneFull, quickFirst) {
		t.Errorf("label = %q", btn.Label)
	}
}

func TestQuickAsk(t *testing.T) {
	for _, in := range []string{
		"야추겜 ㄱㄱ", "야추겜ㄱㄱ", "야추 ㄱ?", "야추 한판 하자", "야추 한 판?", "야추게임 할 사람", "야추 할래?", "야추 한판 ㄱ", "심심한데 야추 하자",
		"야추 한번 하자", "야추 한판 더?", "야추 한판 ㅋㅋ", "야추 한판~ ㄱ", "야추 할 사람 손", "야추 ㄱㄱㄱ!!",
	} {
		if !quickAsk(in) {
			t.Errorf("quickAsk(%q) = false, want true", in)
		}
	}
	for _, in := range []string{
		"", "야추", "야추겜 졌다", "야추 고수", "야추 한판 졌음", "야추겜 재밌었다", "치킨 ㄱㄱ", "어제 야추 했는데",
		"어제 야추 하자고 했는데 안했네", "야추겜 하자고 했잖아", "야추 ㄱ 아니고", "야추 ㄱㅅ", "야추 ㄱㅊ", "야추 ㄱㄴ",
	} {
		if quickAsk(in) {
			t.Errorf("quickAsk(%q) = true, want false", in)
		}
	}
}

func TestQuickDecide(t *testing.T) {
	c := NewQuick(session.New())
	for id := range config.Channels {
		if !c.Decide(id, false, "야추겜 ㄱㄱ") {
			t.Errorf("채널 %s: 직접 부르면 두 방 모두 열려야 한다", id)
		}
		if c.Decide(id, true, "야추겜 ㄱㄱ") {
			t.Errorf("채널 %s: 봇 메시지에 반응했다", id)
		}
		if c.Decide(id, false, "/야추겜 ㄱㄱ") || c.Decide(id, false, "!야추겜 ㄱㄱ") {
			t.Errorf("채널 %s: 명령어에 반응했다", id)
		}
	}
	if c.Decide("0", false, "야추겜 ㄱㄱ") {
		t.Error("등록 안 된 채널에서 반응했다")
	}
}
