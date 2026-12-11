# Handoff

> 하루 작업이 끝날 때마다 이 파일을 **덮어써서** 갱신한다. 지난 기록은 `git log -p docs/handoff.md`로 본다.
> 새 세션은 이 파일 → `docs/exec-plans/active/` 순서로 읽고 시작한다.

- 마지막 갱신: 2026-12-11
- 브랜치: `feat/split-bill` (`feat/phase1-chicken`은 PR #2로 main에 병합됨)
- 진행 중 계획: [split-bill.md](exec-plans/active/split-bill.md), [phase1-chicken.md](exec-plans/active/phase1-chicken.md)(수동 확인만 남음)

## 오늘 한 것

- PR #2를 main에 병합했다. 2026-11-30에 EC2로 배포한 코드와 같다.
- 정산을 N분의 1 계산으로 바꾸고 야추 판을 놀이로 분리했다([ADR 0006](adr/0006-split-bill-and-yacht-as-play.md)).
  - `정산 84000 @철수 @영희` → 1인당 금액 (`settle/`, `features/settle.go`)
  - "야추겜 ㄱㄱ" → 바로 모집, 꼴찌만 발표 (`features/quick.go`, 옛 `chicken.go`)
  - "치킨 시킬까?" → 시간 투표 제안

## 다음 할 것

1. `feat/split-bill` PR을 병합하고 `scripts/deploy.sh deploy zzezze`로 배포한다. **EC2에는 아직 예전 버전(꼴찌가 쏘는 판)이 있다.**
2. 서버에서 손으로 확인한다: 정산 답장, 야추 2명 이상 결과, 끝난 판 버튼, 밈 30분 쿨다운, 모집 중 종료 안내.
3. 확인이 끝나면 두 exec-plan을 `completed/`로 옮긴다.

## 막힌 것 / 사용자에게 필요한 것

- 남은 브랜치 `claude/great-albattani-dtj07o`(방 구분 폐지, 음식 전체로 트리거 확장)와 `claude/stoic-brown-623ddx`(약속 카드, AI 판정)를 어떻게 할지 정해야 한다. 둘 다 main과 충돌하고 ADR 번호 0006·0007이 겹친다.
- 2번방 실제 문장으로 `features/testdata/nudge_*.txt`를 채워야 한다(지금은 초안).
- `voice/lines.go` 대사는 초안이다.
- AWS 무료 플랜이 2027-05-06에 끝난다. 그 전에 유료 전환 여부를 정한다.

## 새로 내린 결정

- 정산 인원은 멘션한 사람 + 쓴 사람이고, 쓴 사람이 결제자다(사용자 결정).
- 10원 미만은 버린다. 걷는 돈이 총액을 넘지 않게 하기 위해서다.
- 야추는 직접 부를 때만 열고 돈 얘기를 하지 않는다(사용자 결정).
