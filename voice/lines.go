// Package voice 는 봇이 하는 모든 말을 한 곳에 모은 대사집이다.
//
// 로직 코드에는 한국어 문자열을 직접 쓰지 않고 Say(키, 톤, ...) 로만 가져온다.
// 새 밈이 생기면 이 파일의 lines 표만 고치면 된다.
//
//	full: 원정 멤버 전용 방(2번방). 방 밈 말투 풀파워.
//	mild: 비핵심 인원이 있는 방(1번방). 가벼운 밈만.
package voice

import (
	"slices"
	"strings"

	"zzezze-bot/config"
)

// Key 는 대사 상황 이름이다.
type Key string

const (
	MemeReply          Key = "meme.reply"           // 쮀쮀이야 밈에 자동 반응
	NudgeChicken       Key = "nudge.chicken"        // "치킨 시킬까?" → 시간 투표 제안
	NudgeTime          Key = "nudge.time"           // "몇시?" → 시간 투표 제안
	NudgeMuted         Key = "nudge.muted"          // [오늘 그만] 눌렀을 때
	YachtOpen          Key = "yacht.open"           // 참가 모집 시작
	YachtJoined        Key = "yacht.joined"         // {user} 참가
	YachtCancel        Key = "yacht.cancel"         // 참가자 부족으로 취소
	YachtTie           Key = "yacht.tie"            // 동점 재굴림
	YachtLoser         Key = "yacht.loser"          // {user} 꼴찌
	TimePollTitle      Key = "time.poll.title"      // 시간 투표 질문
	TimeOptionToday    Key = "time.option.today"    // 투표 선택지 "오늘 {hour}시"
	TimeOptionTomorrow Key = "time.option.tomorrow" // 투표 선택지 "내일 {hour}시"
	TimePollFailed     Key = "time.poll.failed"     // 투표 게시 실패 (권한 등)
	SessionExpired     Key = "session.expired"      // 만료된 버튼을 눌렀을 때
	SessionRestart     Key = "session.restart"      // 봇 재시작으로 판 취소
	NotYourButton      Key = "button.notyours"      // 남의 판 버튼을 눌렀을 때
	WrongChannel       Key = "channel.wrong"        // 기능이 꺼진 채널에서 커맨드 사용
	AlreadyInGame      Key = "session.busy"         // 이미 진행 중인 판이 있을 때
	TimeBtnLabel       Key = "time.btn.poll"        // [⏰ 시간 투표] 버튼 라벨
	MuteBtnLabel       Key = "nudge.btn.mute"       // [🔕 오늘 그만] 버튼 라벨
	JoinBtnLabel       Key = "yacht.btn.join"       // [🙋 참가] 버튼 라벨
	SettleResult       Key = "settle.result"        // 정산 결과 {total} {n} {each} {from} {to}
	SettleRemainder    Key = "settle.remainder"     // 10원 미만을 버렸을 때 덧붙이는 안내
	SettleUsage        Key = "settle.usage"         // 금액이나 멘션이 빠졌을 때 사용법
)

// keys 는 선언된 모든 대사 키 목록이다. 새 키를 만들면 여기에도 추가한다.
// 테스트(TestKeyListMatchesTable)가 이 목록과 lines 표가 같은 집합인지 확인한다.
var keys = []Key{
	MemeReply, NudgeChicken, NudgeTime, NudgeMuted,
	YachtOpen, YachtJoined, YachtCancel, YachtTie, YachtLoser,
	TimePollTitle, TimeOptionToday, TimeOptionTomorrow, TimePollFailed, SessionExpired, SessionRestart, NotYourButton, WrongChannel, AlreadyInGame,
	TimeBtnLabel, MuteBtnLabel, JoinBtnLabel,
	SettleResult, SettleRemainder, SettleUsage,
}

type toneLines map[config.Tone][]string

var lines = map[Key]toneLines{
	MemeReply: {
		config.ToneFull: {"쮀쮀이야 티~원~ 🙌", "아.. 예?.. 쮀쮀이야~", "쮀쮀쮀쮀 쮀쮀이야!!", "줴~랄~ 쮀쮀이야 ㅋㅋ"},
		config.ToneMild: {"쮀쮀이야! 🙌", "쮀쮀이야~"},
	},
	NudgeChicken: {
		config.ToneFull: {"아.. 예?.. 치킨이요? 줴~랄~ 그래서 몇시에 먹을 건데요 ⏰", "치킨 얘기 나왔다 쮀쮀이야~ 말만 하지 말고 시간부터 정하시죠 ㅋㅋ ⏰"},
		config.ToneMild: {"치킨 언제 먹을까요? 시간 투표 올려드릴까요? ⏰"},
	},
	NudgeTime: {
		config.ToneFull: {"아.. 예?.. 몇시냐고요? 투표로 정하시죠 줴~랄~ ⏰", "또 시간 못 정하고 있네 ㅋㅋ 투표 ㄱㄱ ⏰"},
		config.ToneMild: {"시간 투표 올려드릴까요? ⏰"},
	},
	NudgeMuted: {
		config.ToneFull: {"아.. 예.. 오늘은 조용히 있겠습니다 🤐", "넵 오늘은 입 닫습니다 쮀쮀.."},
		config.ToneMild: {"오늘은 조용히 있을게요 🤐"},
	},
	YachtOpen: {
		config.ToneFull: {"🎲 야추 한 판! 60초 안에 [참가] 누르세요. 꼴찌 정합니다 줴~랄~", "🎲 쫄리면 뒤지시든가~ 60초 안에 참가 ㄱㄱ"},
		config.ToneMild: {"🎲 야추 한 판! 60초 안에 [참가]를 눌러주세요. 최저점이 꼴찌!"},
	},
	YachtJoined: {
		config.ToneFull: {"{user} 참가 ㅋㅋ 쮀쮀이야~", "{user} 들어왔다 아.. 예?.."},
		config.ToneMild: {"{user} 참가!"},
	},
	YachtCancel: {
		config.ToneFull: {"아.. 예?.. 혼자 하실 거예요? 줴~랄~ 취소입니다", "참가자 부족 ㅋㅋ 다들 쫄았네 취소~"},
		config.ToneMild: {"참가자가 부족해서 취소됐어요."},
	},
	YachtTie: {
		config.ToneFull: {"동점?? 줴~랄~ 한 번 더 굴립니다 🎲", "아.. 예?.. 동점이네요 재대결 ㄱㄱ"},
		config.ToneMild: {"동점! 한 번 더 굴립니다 🎲"},
	},
	YachtLoser: {
		config.ToneFull: {"🎲 오늘의 꼴찌: {user} ㅋㅋㅋ 쮀쮀이야 티~원~", "아.. 예?.. {user} 님이 꼴찌랍니다 줴~랄~ 🎲"},
		config.ToneMild: {"🎲 꼴찌: {user}!"},
	},
	TimePollTitle: {
		config.ToneFull: {"몇시에 봄? 되는 시간 다 찍어라 (복수 선택)", "아.. 예?.. 몇시요? 가능한 시간 다 고르세요"},
		config.ToneMild: {"가능한 시간을 모두 골라주세요"},
	},
	TimeOptionToday: {
		config.ToneFull: {"오늘 {hour}시"},
		config.ToneMild: {"오늘 {hour}시"},
	},
	TimeOptionTomorrow: {
		config.ToneFull: {"내일 {hour}시"},
		config.ToneMild: {"내일 {hour}시"},
	},
	TimePollFailed: {
		config.ToneFull: {"아.. 예?.. 투표를 못 올렸어요 줴~랄~ (봇 권한 확인 필요)"},
		config.ToneMild: {"투표를 올리지 못했어요. 봇 권한을 확인해 주세요."},
	},
	SessionExpired: {
		config.ToneFull: {"아.. 예?.. 이미 끝난 판입니다 줴~랄~"},
		config.ToneMild: {"이미 끝난 판이에요."},
	},
	SessionRestart: {
		config.ToneFull: {"⚠️ 봇 재시작으로 판 취소 (포인트 이동 없음) 아.. 예.."},
		config.ToneMild: {"⚠️ 봇 재시작으로 취소됐어요 (포인트 이동 없음)."},
	},
	NotYourButton: {
		config.ToneFull: {"아.. 예?.. 님 판 아닌데요 줴~랄~"},
		config.ToneMild: {"이 버튼은 다른 분 차례예요."},
	},
	WrongChannel: {
		config.ToneFull: {"여기선 안 됩니다 아.. 예.."},
		config.ToneMild: {"이 방에서는 쓸 수 없어요."},
	},
	AlreadyInGame: {
		config.ToneFull: {"이미 판 하나 하고 있잖아요 줴~랄~"},
		config.ToneMild: {"이미 진행 중인 판이 있어요."},
	},
	TimeBtnLabel: {
		config.ToneFull: {"시간 투표"},
		config.ToneMild: {"시간 투표"},
	},
	MuteBtnLabel: {
		config.ToneFull: {"오늘 그만"},
		config.ToneMild: {"오늘 그만"},
	},
	JoinBtnLabel: {
		config.ToneFull: {"참가"},
		config.ToneMild: {"참가"},
	},
	SettleResult: {
		config.ToneFull: {"💸 {total}원 ÷ {n}명, 1인당 **{each}원** 줴~랄~\n{from} → {to}"},
		config.ToneMild: {"💸 {total}원 ÷ {n}명, 1인당 **{each}원**\n{from} → {to}"},
	},
	SettleRemainder: {
		config.ToneFull: {"(10원 미만은 버렸음. 남는 건 결제한 사람이 부담 ㅋㅋ)"},
		config.ToneMild: {"(10원 미만은 버렸어요. 차액은 결제한 분이 부담합니다.)"},
	},
	SettleUsage: {
		config.ToneFull: {"아.. 예?.. 이렇게 치셔야죠: `정산 84000 @철수 @영희` (본인은 자동 포함)"},
		config.ToneMild: {"이렇게 써주세요: `정산 84000 @철수 @영희` (본인은 자동으로 포함돼요)"},
	},
}

// AllKeys 는 선언된 모든 대사 키를 반환한다 (테스트와 점검용).
func AllKeys() []Key {
	return slices.Clone(keys)
}

// Picker 는 변형 n개 중 하나의 인덱스를 고른다. 운영에서는 rand.IntN, 테스트에서는 고정값.
type Picker func(n int) int

// Say 는 키와 톤에 맞는 대사 하나를 골라 치환자({user} 등)를 채워 돌려준다.
// repl 은 strings.NewReplacer 형식의 (old, new) 쌍이다.
// 모르는 키면 빈 문자열, 모르는 톤이면 mild 로 대체한다.
func Say(k Key, tone config.Tone, pick Picker, repl ...string) string {
	tl, ok := lines[k]
	if !ok {
		return ""
	}
	variants := tl[tone]
	if len(variants) == 0 {
		variants = tl[config.ToneMild]
	}
	if len(variants) == 0 {
		return ""
	}
	i := pick(len(variants))
	if i < 0 || i >= len(variants) {
		i = 0
	}
	s := variants[i]
	if len(repl) >= 2 {
		s = strings.NewReplacer(repl...).Replace(s)
	}
	return s
}

// 주사위 눈 텍스트. 서버 커스텀 이모지를 올리면 버튼용 이모지는 2차에서 추가한다.
var dieFaces = [...]string{"⚀", "⚁", "⚂", "⚃", "⚄", "⚅"}

// Die 는 1~6 주사위 눈을 문자로 돌려준다. 범위 밖이면 "?".
func Die(n int) string {
	if n < 1 || n > 6 {
		return "?"
	}
	return dieFaces[n-1]
}
