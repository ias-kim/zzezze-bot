package voice

import (
	"strings"
	"testing"

	"zzezze-bot/config"
)

// 첫 번째 변형을 고르는 결정적 picker.
func first(int) int { return 0 }

func TestEveryKeyHasBothTones(t *testing.T) {
	for _, k := range AllKeys() {
		for _, tone := range []config.Tone{config.ToneFull, config.ToneMild} {
			if n := len(lines[k][tone]); n == 0 {
				t.Errorf("key %q has no %q lines", k, tone)
			}
		}
	}
}

// 상수 목록(keys)과 대사 표(lines)가 정확히 같은 집합인지 확인한다.
// 상수만 선언하고 표에 대사를 안 넣은 키, 표에만 있고 목록에 없는 키를 둘 다 잡는다.
func TestKeyListMatchesTable(t *testing.T) {
	seen := map[Key]bool{}
	for _, k := range keys {
		if seen[k] {
			t.Errorf("key %q listed twice", k)
		}
		seen[k] = true
		if _, ok := lines[k]; !ok {
			t.Errorf("key %q is declared but has no lines", k)
		}
	}
	for k := range lines {
		if !seen[k] {
			t.Errorf("lines has %q but it is missing from keys list", k)
		}
	}
}

func TestSayReplacesPlaceholders(t *testing.T) {
	got := Say(YachtLoser, config.ToneFull, first, "{user}", "니얼굴디크")
	if !strings.Contains(got, "니얼굴디크") {
		t.Errorf("placeholder not replaced: %q", got)
	}
	if strings.Contains(got, "{user}") {
		t.Errorf("raw placeholder left: %q", got)
	}
}

func TestSayUsesPicker(t *testing.T) {
	variants := lines[MemeReply][config.ToneFull]
	if len(variants) < 2 {
		t.Skip("need 2+ variants")
	}
	last := func(n int) int { return n - 1 }
	if got := Say(MemeReply, config.ToneFull, last); got != variants[len(variants)-1] {
		t.Errorf("Say with last picker = %q, want %q", got, variants[len(variants)-1])
	}
}

func TestSayPickerOutOfRangeIsClamped(t *testing.T) {
	bad := func(n int) int { return n + 5 }
	if got := Say(MemeReply, config.ToneMild, bad); got == "" {
		t.Error("out-of-range picker should not produce empty line")
	}
	neg := func(int) int { return -1 }
	if got := Say(MemeReply, config.ToneMild, neg); got == "" {
		t.Error("negative picker should not produce empty line")
	}
}

func TestSayUnknownKeyOrTone(t *testing.T) {
	if got := Say(Key("nope"), config.ToneFull, first); got != "" {
		t.Errorf("unknown key should return empty, got %q", got)
	}
	// 모르는 톤이면 mild 로 대체한다 (안전한 쪽).
	got := Say(MemeReply, config.Tone("weird"), first)
	if got != lines[MemeReply][config.ToneMild][0] {
		t.Errorf("unknown tone should fall back to mild, got %q", got)
	}
}

func TestDie(t *testing.T) {
	for n := 1; n <= 6; n++ {
		if Die(n) == "" {
			t.Errorf("Die(%d) empty", n)
		}
	}
	if Die(1) == Die(2) {
		t.Error("dice faces must differ")
	}
	for _, n := range []int{0, 7, -1} {
		if Die(n) != "?" {
			t.Errorf("Die(%d) = %q, want ?", n, Die(n))
		}
	}
}

// 시간 투표 선택지 라벨은 {hour} 를 치환하고, 오늘/내일이 구분돼야 한다.
func TestTimeOptionLabels(t *testing.T) {
	for _, tone := range []config.Tone{config.ToneFull, config.ToneMild} {
		today := Say(TimeOptionToday, tone, first, "{hour}", "18")
		tomorrow := Say(TimeOptionTomorrow, tone, first, "{hour}", "18")
		if !strings.Contains(today, "18") || !strings.Contains(tomorrow, "18") {
			t.Errorf("tone %q: hour not replaced: %q / %q", tone, today, tomorrow)
		}
		if today == tomorrow {
			t.Errorf("tone %q: today and tomorrow labels are the same: %q", tone, today)
		}
		if Say(TimePollFailed, tone, first) == "" {
			t.Errorf("tone %q: TimePollFailed is empty", tone)
		}
	}
}

// 야추는 놀이다. 돈 낼 사람을 정하는 말이 섞이면 안 된다(ADR 0006). 모든 변형을 본다.
func TestYachtLinesDoNotMentionPaying(t *testing.T) {
	for _, k := range []Key{YachtOpen, YachtJoined, YachtCancel, YachtTie, YachtLoser, JoinBtnLabel} {
		for tone, variants := range lines[k] {
			for _, l := range variants {
				for _, bad := range []string{"치킨", "쏩니다", "쏘신", "스폰서", "🍗", "잘 먹겠"} {
					if strings.Contains(l, bad) {
						t.Errorf("%s/%s 에 %q: %q", k, tone, bad, l)
					}
				}
			}
		}
	}
}

func TestNudgeChickenDoesNotMentionPaying(t *testing.T) {
	for tone, variants := range lines[NudgeChicken] {
		for _, l := range variants {
			if strings.Contains(l, "쏘") || strings.Contains(l, "쏠") || strings.Contains(l, "야추") || strings.Contains(l, "주사위") {
				t.Errorf("%s: 치킨 제안은 시간 투표여야 한다: %q", tone, l)
			}
		}
	}
}
