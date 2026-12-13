# krealty

한국 부동산 숫자를 다루는 작은 Go 모듈이에요. 표준 라이브러리만 씁니다.

- **money**: "5억 3,000만", "2억5천", "1.5억", "250만원" 같은 금액을 원 단위 정수로 바꾸고(Parse), 다시 "5억 3,000만"으로 씁니다(Format).
- **yield**: 매매가·보증금·월세로 수익률(%)을 계산하고, 목표 수익률에서 적정 매매가를 거꾸로 구합니다.
- **area**: 평 ↔ ㎡ 변환 (1평 = 400/121 ≈ 3.305785㎡).
- **cmd/krealty**: 위 기능을 쓰는 CLI.

## 설치

```sh
go install github.com/kimrakji/krealty/cmd/krealty@v0.1.0   # CLI
go get github.com/kimrakji/krealty@v0.1.0                    # 라이브러리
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

- 매물 표기 관례대로, 억 뒤에 단위 없이 붙은 숫자는 **만 단위**로 읽어요: `2억5천` = 2억 5천만, `5억 3,000` = 5억 3천만.
- 끝에 `원`을 붙이면 꼬리를 그대로 읽어요: `1억 37원` = 100,000,037원.
- 음수, 소수 원, int64를 넘는 금액은 에러예요.

## 퍼징으로 찾은 버그

`Parse(Format(n)) == n`을 확인하는 퍼즈 테스트(`FuzzRoundTrip`)가 0.2초 만에 반례를 찾았어요.

```
Parse(Format(100000037)) = Parse("1억 37") = 100370000
```

"1억 37"은 위 규칙대로 1억 37만으로 읽히기 때문이에요. 그래서 Format은 1억 이상일 때 만 미만 꼬리에 `원`을 붙여 `1억 37원`으로 씁니다. 반례는 `money/testdata/fuzz/FuzzRoundTrip/`에 남겨 두었어요.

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
