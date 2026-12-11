// Package settle 은 모임 비용을 N분의 1로 나누는 순수 로직이다. 디스코드를 모르고, 금액은 정수(원)만 쓴다.
// 계산만 하고 아무것도 저장하지 않는다(ADR 0006).
package settle

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// MaxTotal 은 받는 총액의 상한(1억원)이다. 자릿수를 잘못 친 입력을 거른다.
const MaxTotal = 100_000_000

// unit 보다 작은 끝자리는 버린다. 차액은 결제자가 부담한다.
const unit = 10

// ErrCannotSplit 은 인원이 2명 미만이거나 1인당 금액이 10원보다 작을 때 돌려준다.
var ErrCannotSplit = errors.New("settle: 나눌 수 없는 금액 또는 인원")

// Status 는 메시지를 어떻게 다룰지다.
type Status int

const (
	Ignore Status = iota // 정산을 부른 말이 아니다
	Usage                // 부르긴 했지만 금액이나 멘션이 빠졌다 → 사용법 안내
	OK
)

// Request 는 정산 요청이다. Mentions 는 본문에 나온 순서 그대로이며 중복이 있을 수 있다.
type Request struct {
	Total    int
	Mentions []string
}

var (
	userMention  = regexp.MustCompile(`<@!?(\d+)>`)
	groupMention = regexp.MustCompile(`<@&\d+>|@everyone|@here`) // 몇 명인지 알 수 없어 받지 않는다

	// 8만4천500원 = (만)(천)(나머지) 뒤에 숫자 없는 메모("치킨값")가 올 수 있다. 쉼표는 세 자리마다 있을 때만 받는다.
	amountPattern = regexp.MustCompile(`^(?:(\d{1,5})\s*만)?\s*(?:(\d)\s*천)?\s*(\d{1,3}(?:,\d{3}){1,3}|\d{1,9})?\s*원?(?:\s+(\D*))?$`)

	// "정산" 바로 뒤가 공백, 숫자, 멘션일 때만 부른 말이다("정산서", "정산했어?" 제외).
	callPattern = regexp.MustCompile(`^정산(?:$|[\s\d<@])`)
)

// Parse 는 "정산 84000 @철수 @영희" 형식을 읽는다. 금액과 멘션의 순서는 상관없다.
func Parse(content string) (Request, Status) {
	content = strings.TrimSpace(content)
	if !callPattern.MatchString(content) {
		return Request{}, Ignore
	}
	rest := strings.TrimPrefix(content, "정산")
	var req Request
	for _, m := range userMention.FindAllStringSubmatch(rest, -1) {
		req.Mentions = append(req.Mentions, m[1])
	}
	rest = userMention.ReplaceAllString(rest, " ")
	group := groupMention.MatchString(rest)
	rest = strings.TrimSpace(groupMention.ReplaceAllString(rest, " "))

	total, isAmount := parseAmount(rest)
	switch {
	case isAmount && len(req.Mentions) > 0 && !group:
		req.Total = total
		return req, OK
	case isAmount || rest == "":
		return Request{}, Usage
	case (len(req.Mentions) > 0 || group) && rest[0] >= '0' && rest[0] <= '9':
		return Request{}, Usage // 사람이 있고 숫자로 시작하면 정산하려던 말로 본다
	default:
		return Request{}, Ignore
	}
}

func parseAmount(s string) (int, bool) {
	m := amountPattern.FindStringSubmatch(s)
	if m == nil || m[1]+m[2]+m[3] == "" || strings.Contains(m[4], "씩") { // "원씩"은 총액이 아니다
		return 0, false
	}
	// 자릿수를 정규식이 제한하므로 Atoi 는 넘치지 않는다. 빈 그룹은 0 이 된다.
	man, _ := strconv.Atoi(m[1])
	cheon, _ := strconv.Atoi(m[2])
	plain, _ := strconv.Atoi(strings.ReplaceAll(m[3], ",", ""))
	if (m[2] != "" && plain >= 1000) || (m[1] != "" && plain >= 10000) {
		return 0, false // "8만 50000" 처럼 단위가 겹친다
	}
	if m[1] != "" && m[2] == "" && m[3] != "" && plain < 100 {
		return 0, false // "8만 4"는 8만4천의 오타일 수 있어 되묻는다
	}
	total := man*10000 + cheon*1000 + plain
	return total, total > 0 && total <= MaxTotal
}

// Senders 는 결제자에게 돈을 보낼 사람 목록이다. 중복, 결제자 자신, 봇은 뺀다.
func Senders(payer string, mentions []string, isBot func(id string) bool) []string {
	var out []string
	for _, id := range mentions {
		if id != payer && !isBot(id) && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// Split 은 총액을 n명(결제자 포함)으로 나눈 1인당 금액이다. 10원 미만은 버린다.
// exact 는 버린 금액 없이 나누어떨어졌는지다.
func Split(total, n int) (each int, exact bool, err error) {
	if n < 2 || total < unit*n {
		return 0, false, ErrCannotSplit
	}
	each = total / n / unit * unit
	return each, each*n == total, nil
}

// Comma 는 0 이상의 금액에 세 자리마다 쉼표를 넣는다.
func Comma(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
