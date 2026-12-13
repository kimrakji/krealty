# krealty

한국 부동산 숫자를 다루는 Go 모듈. 표준 라이브러리만 사용한다.

- **money**: "5억 3,000만", "2억5천", "1.5억", "250만원" 같은 금액을 원 단위 정수로 변환(Parse)하고, 다시 "5억 3,000만" 형식으로 출력(Format)
- **yield**: 매매가·보증금·월세로 수익률(%) 계산, 목표 수익률에서 적정 매매가 역산
- **area**: 평 ↔ ㎡ 변환 (1평 = 400/121 ≈ 3.305785㎡)
- **cmd/krealty**: 위 기능을 묶은 CLI

## 설치

```sh
go install github.com/kimrakji/krealty/cmd/krealty@latest   # CLI
go get github.com/kimrakji/krealty@latest                    # 라이브러리
```

## CLI 사용 예

```sh
$ krealty yield --price "5억" --deposit "5천만" --rent "250만"
수익률 6.67% (매매가 5억, 보증금 5,000만, 월세 250만)

$ krealty parse "5억3천"
530,000,000원 (5억 3,000만)

$ krealty price --target 6 --deposit "5천만" --rent "250만"
목표 6.00%의 적정 매매가: 5억 5,000만 (550,000,000원)

$ krealty area --sqm 84
84.00㎡ = 25.41평
```

## 라이브러리 사용 예

```go
n, _ := money.Parse("2억5천")          // 250000000
s := money.Format(530_000_000)         // "5억 3,000만"
y, _ := yield.Yield(5e8, 5e7, 2.5e6)   // 6.666...
```

## 금액 해석 규칙

- 매물 표기 관례에 따라, 억 뒤에 단위 없이 붙은 숫자는 **만 단위**로 해석한다: `2억5천` = 2억 5천만, `5억 3,000` = 5억 3천만.
- 끝에 `원`을 붙이면 꼬리를 그대로 해석한다: `1억 37원` = 100,000,037원.
- 음수, 원 미만 소수, int64 범위를 넘는 금액은 에러로 처리한다.

## 퍼징으로 찾은 버그

`Parse(Format(n)) == n`을 검증하는 퍼즈 테스트(`FuzzRoundTrip`)가 0.2초 만에 반례를 찾았다.

```
Parse(Format(100000037)) = Parse("1억 37") = 100370000
```

"1억 37"이 위 규칙에 따라 1억 37만으로 해석되기 때문이다. 수정 후 Format은 1억 이상일 때 만 미만 꼬리에 `원`을 붙여 `1억 37원`으로 출력한다. 반례는 `money/testdata/fuzz/FuzzRoundTrip/`에 보관되어 매 테스트마다 재검사된다.

```sh
go test ./...                                        # 표 테스트 + 저장된 반례
go test ./money -run='^$' -fuzz=FuzzRoundTrip -fuzztime=20s
go test ./money -run='^$' -fuzz=FuzzParse -fuzztime=20s
```

## 다음 계획

- 취득세·중개보수 계산
- 전세가율, 대출 포함 수익률(레버리지)
- 공공데이터 실거래가 금액 형식(`"53,000"` 만원 단위) 지원
- 면적 문자열 파싱 ("84.97㎡", "25평")

## 라이선스

MIT
