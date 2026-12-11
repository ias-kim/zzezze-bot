package settle

import (
	"errors"
	"slices"
	"testing"
)

func TestParseOK(t *testing.T) {
	cases := []struct {
		in       string
		total    int
		mentions []string
	}{
		{"정산 84000 <@1> <@2>", 84000, []string{"1", "2"}},
		{"정산 84,000 <@1>", 84000, []string{"1"}},
		{"정산 1,284,000원 <@1>", 1284000, []string{"1"}},
		{"정산 84000원 <@!1>", 84000, []string{"1"}},
		{"정산 <@1> <@2> 84000", 84000, []string{"1", "2"}},
		{"정산 <@1> 84000 <@2>", 84000, []string{"1", "2"}},
		{"  정산84000<@1>  ", 84000, []string{"1"}},
		{"정산 8만4천원 <@1>", 84000, []string{"1"}},
		{"정산 8만 4천 <@1>", 84000, []string{"1"}},
		{"정산 8만4000 <@1>", 84000, []string{"1"}},
		{"정산 8만4천500원 <@1>", 84500, []string{"1"}},
		{"정산 12만 <@1>", 120000, []string{"1"}},
		{"정산 5천원 <@1>", 5000, []string{"1"}},
		{"정산 100000000 <@1>", MaxTotal, []string{"1"}},
		{"정산 84000 <@1> 치킨값", 84000, []string{"1"}},
		{"정산 8만 4천원 <@1>\n감사합니다", 84000, []string{"1"}},
		{"정산 84000 <@1> <@1>", 84000, []string{"1", "1"}}, // 중복은 People 이 거른다
	}
	for _, c := range cases {
		req, st := Parse(c.in)
		if st != OK || req.Total != c.total || !slices.Equal(req.Mentions, c.mentions) {
			t.Errorf("Parse(%q) = (%+v, %v), want total=%d mentions=%v", c.in, req, st, c.total, c.mentions)
		}
	}
}

func TestParseUsage(t *testing.T) {
	for _, in := range []string{
		"정산",
		" 정산 ",
		"정산 84000",
		"정산 8만4천원",
		"정산 <@1>",
		"정산 0 <@1>",
		"정산 84,00 <@1>",
		"정산 100000001 <@1>",
		"정산 99999999999999999999999 <@1>",
		"정산 9999만9천 100000 <@1>",
		"정산 8만 4 <@1>",    // "8만 4천"의 오타일 수 있다
		"정산 84000원씩 <@1>", // 총액이 아니라 1인당 금액이다
		"정산 84000 원씩 <@1>",
		"정산 84000 <@1> 5000",
		"정산 84000 <@&99>",
		"정산 84000 @everyone",
		"정산 84000 @here",
	} {
		if req, st := Parse(in); st != Usage {
			t.Errorf("Parse(%q) = (%+v, %v), want Usage", in, req, st)
		}
	}
}

func TestParseIgnore(t *testing.T) {
	for _, in := range []string{
		"", "정산 언제 하지", "정산했어?", "정산은 내일", "정산 2차는 나중에",
		"어제 정산 84000 <@1>", "84000 <@1>", "정산해줘 <@1>",
		"정산서 <@1> 3건 보냄", "정산 <@1> 내일 3시에 보자", "정산했어? <@1> 5만원 보냄", "정산 -5000 <@1>", "/정산 84000 <@1>",
	} {
		if req, st := Parse(in); st != Ignore {
			t.Errorf("Parse(%q) = (%+v, %v), want Ignore", in, req, st)
		}
	}
}

func TestSenders(t *testing.T) {
	isBot := func(id string) bool { return id == "bot" }
	cases := []struct {
		name     string
		mentions []string
		want     []string
	}{
		{"순서 유지", []string{"b", "a"}, []string{"b", "a"}},
		{"중복 제거", []string{"a", "b", "a"}, []string{"a", "b"}},
		{"자기 자신 제외", []string{"me", "a"}, []string{"a"}},
		{"봇 제외", []string{"bot", "a"}, []string{"a"}},
		{"아무도 안 남음", []string{"me", "bot"}, nil},
	}
	for _, c := range cases {
		if got := Senders("me", c.mentions, isBot); !slices.Equal(got, c.want) {
			t.Errorf("%s: Senders = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestSplit(t *testing.T) {
	cases := []struct {
		total, n, each int
		exact          bool
	}{
		{84000, 4, 21000, true},
		{10000, 3, 3330, false},
		{10010, 2, 5000, false}, // 5005 → 10원 미만 버림
		{20, 2, 10, true},
		{MaxTotal, 3, 33333330, false},
	}
	for _, c := range cases {
		each, exact, err := Split(c.total, c.n)
		if err != nil || each != c.each || exact != c.exact {
			t.Errorf("Split(%d, %d) = (%d, %v, %v), want (%d, %v)", c.total, c.n, each, exact, err, c.each, c.exact)
		}
	}
	for _, c := range [][2]int{{84000, 1}, {84000, 0}, {19, 2}, {0, 2}, {-100, 2}} {
		if _, _, err := Split(c[0], c[1]); !errors.Is(err, ErrCannotSplit) {
			t.Errorf("Split(%d, %d) err = %v, want ErrCannotSplit", c[0], c[1], err)
		}
	}
}

// 결제자를 뺀 사람들이 보낸 합계가 총액을 넘으면 결제자가 돈을 남기게 된다.
func TestSplitNeverOvercharges(t *testing.T) {
	for n := 2; n <= 30; n++ {
		for total := 10 * n; total < 10*n+3000; total += 7 {
			each, _, err := Split(total, n)
			if err != nil {
				t.Fatalf("Split(%d, %d): %v", total, n, err)
			}
			if each*(n-1) > total {
				t.Fatalf("Split(%d, %d) = %d: 걷는 돈이 총액보다 많다", total, n, each)
			}
		}
	}
}

func TestComma(t *testing.T) {
	for n, want := range map[int]string{0: "0", 10: "10", 999: "999", 1000: "1,000", 84000: "84,000", 100000000: "100,000,000"} {
		if got := Comma(n); got != want {
			t.Errorf("Comma(%d) = %q, want %q", n, got, want)
		}
	}
}
