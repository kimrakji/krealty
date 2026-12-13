// Command krealty is a small CLI for Korean real-estate numbers.
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/kimrakji/krealty/area"
	"github.com/kimrakji/krealty/money"
	"github.com/kimrakji/krealty/yield"
)

const usage = `krealty: 한국 부동산 숫자 도구

사용법:
  krealty parse "5억3천"
  krealty format 530000000
  krealty yield --price "5억" --deposit "5천만" --rent "250만"
  krealty price --target 6 --deposit "5천만" --rent "250만"
  krealty area --pyeong 25    |  krealty area --sqm 84
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "parse":
		err = runParse(os.Args[2:])
	case "format":
		err = runFormat(os.Args[2:])
	case "yield":
		err = runYield(os.Args[2:])
	case "price":
		err = runPrice(os.Args[2:])
	case "area":
		err = runArea(os.Args[2:])
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	default:
		err = fmt.Errorf("알 수 없는 명령: %s\n\n%s", os.Args[1], usage)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "krealty:", err)
		os.Exit(1)
	}
}

func runParse(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf(`금액 하나를 주세요: krealty parse "5억3천"`)
	}
	n, err := money.Parse(args[0])
	if err != nil {
		return err
	}
	fmt.Printf("%s원 (%s)\n", commaInt(n), money.Format(n))
	return nil
}

func runFormat(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("숫자 하나를 주세요: krealty format 530000000")
	}
	n, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return err
	}
	fmt.Println(money.Format(n))
	return nil
}

func runYield(args []string) error {
	fs := flag.NewFlagSet("yield", flag.ContinueOnError)
	price := fs.String("price", "", "매매가 (예: 5억)")
	deposit := fs.String("deposit", "0", "보증금 (예: 5천만)")
	rent := fs.String("rent", "", "월세 (예: 250만)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	p, d, r, err := parse3(*price, *deposit, *rent)
	if err != nil {
		return err
	}
	y, err := yield.Yield(p, d, r)
	if err != nil {
		return err
	}
	fmt.Printf("수익률 %.2f%% (매매가 %s, 보증금 %s, 월세 %s)\n", y, money.Format(p), money.Format(d), money.Format(r))
	return nil
}

func runPrice(args []string) error {
	fs := flag.NewFlagSet("price", flag.ContinueOnError)
	target := fs.Float64("target", 0, "목표 수익률 % (예: 6)")
	deposit := fs.String("deposit", "0", "보증금")
	rent := fs.String("rent", "", "월세")
	if err := fs.Parse(args); err != nil {
		return err
	}
	_, d, r, err := parse3("0", *deposit, *rent)
	if err != nil {
		return err
	}
	p, err := yield.PriceFor(*target, d, r)
	if err != nil {
		return err
	}
	fmt.Printf("목표 %.2f%%의 적정 매매가: %s (%s원)\n", *target, money.Format(p), commaInt(p))
	return nil
}

func runArea(args []string) error {
	fs := flag.NewFlagSet("area", flag.ContinueOnError)
	py := fs.Float64("pyeong", 0, "평")
	sqm := fs.Float64("sqm", 0, "제곱미터")
	if err := fs.Parse(args); err != nil {
		return err
	}
	switch {
	case *py > 0:
		fmt.Printf("%.2f평 = %.2f㎡\n", *py, area.ToSqm(*py))
	case *sqm > 0:
		fmt.Printf("%.2f㎡ = %.2f평\n", *sqm, area.ToPyeong(*sqm))
	default:
		return fmt.Errorf("--pyeong 또는 --sqm 을 주세요")
	}
	return nil
}

func parse3(a, b, c string) (int64, int64, int64, error) {
	var out [3]int64
	for i, s := range []string{a, b, c} {
		if s == "" {
			return 0, 0, 0, fmt.Errorf("--price와 --rent는 필수예요")
		}
		n, err := money.Parse(s)
		if err != nil {
			return 0, 0, 0, err
		}
		out[i] = n
	}
	return out[0], out[1], out[2], nil
}

func commaInt(n int64) string {
	s := strconv.FormatInt(n, 10)
	out := []byte{}
	for i := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, s[i])
	}
	return string(out)
}
