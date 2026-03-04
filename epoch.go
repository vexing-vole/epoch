package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	if len(os.Args) <= 1 {
		printUsage()
		return
	}

	value, from, to, err := extractValuesFromArgs(os.Args[1:])
	if err != nil {
		fmt.Println(err)
		return
	}

	if value == "-" {
		reader := bufio.NewReader(os.Stdin)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF && len(line) > 0 {
					eval(line, from, to)
				}
				return
			} else {
				value, _ := strings.CutSuffix(line, "\n")
				value, _ = strings.CutSuffix(value, "\n")
				if len(value) > 0 {
					eval(value, from, to)
				}
			}
		}
	}

	eval(value, from, to)
}

func printUsage() {
	fmt.Println("Usage: epoch <value> <unit> to <unit>")
	fmt.Println("supported units are: date, datetime, esec, eday, emil")
	fmt.Println("those supported units have shorthands: d, dt, es, ed, em")
	fmt.Println("- date: yyyy-MM-dd, like 2024-07-13")
	fmt.Println("- datetime: yyyy-MM-ddThh:mm:ssZ, as defined in RFC3339, like 2024-07-13T11:00:00+02:00")
	fmt.Println("- eday: epoch day, like 19917")
	fmt.Println("- esec: epoch second, like 1720861200")
	fmt.Println("- emil: epoch millisecond, like 1720861200000")
	fmt.Println("- enan: epoch nanosecond, like 1720861200000000000")
	fmt.Println("special value 'now' can be used in place of value and source unit, like: epoch now to date")
	fmt.Println("'-' can be used in place of value to read stdin")
	return
}

func eval(value string, from string, to string) {
	t, err := inputToTime(value, from)
	if err != nil {
		fmt.Println(err)
		return
	}

	res, err := timeToOutput(*t, to)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res)
}

func extractValuesFromArgs(args []string) (string, string, string, error) {
	sep := 0
	for i, arg := range args {
		if arg == "to" {
			sep = i
			break
		}
	}

	switch sep {
	case 1:
		if len(args) == 3 {
			return args[0], "", args[2], nil
		} else {
			return "", "", "", errors.New("'to' in second position, expected 'epoch now to <unit>'")
		}
	case 2:
		if len(args) == 4 {
			return args[0], args[1], args[3], nil
		} else {
			return "", "", "", errors.New("'to' in third position, expected 'epoch <value> <unit> to <unit>'")
		}
	default:
		return "", "", "", errors.New("'to' is missing or misplaced")
	}
}

func inputToTime(value string, unit string) (*time.Time, error) {
	if value == "now" {
		t := time.Now()
		return &t, nil
	}

	switch unit {
	case "eday", "ed", "esec", "es", "emil", "em", "enan", "en":
		return int64StringToTime(value, unit)
	case "date", "d":
		t, err := time.Parse("2006-01-02", value)
		if err != nil {
			return nil, errors.New("date could not be parsed, expected format yyyy-MM-dd")
		} else {
			return &t, nil
		}
	case "datetime", "dt":
		t, err := time.Parse(time.RFC3339, value)
		if err != nil {
			return nil, errors.New("datetime could not be parsed, expected format yyyy-MM-ddThh:mm:ssZ")
		} else {
			return &t, nil
		}
	default:
		return nil, errors.New(fmt.Sprintf("input unit '%v' is not supported", unit))
	}
}

func int64StringToTime(value string, unit string) (*time.Time, error) {
	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("%v is an invalid value for unit %v", value, unit))
	}

	var t time.Time

	switch unit {
	case "eday":
		t = time.Unix(number*24*60*60, 0)
	case "esec":
		t = time.Unix(number, 0)
	case "emil":
		t = time.Unix(number/1000, number%1000*1000)
	case "enan":
		t = time.Unix(number/1000000000, number%1000000000)
	default:
		return nil, errors.New(fmt.Sprintf("input unit '%v' is not supported", unit))
	}

	return &t, nil
}

func timeToOutput(t time.Time, unit string) (string, error) {
	switch unit {
	case "eday", "ed":
		return strconv.FormatInt(t.Unix()/(24*60*60), 10), nil
	case "esec", "es":
		return strconv.FormatInt(t.Unix(), 10), nil
	case "emil", "em":
		return strconv.FormatInt(t.UnixMilli(), 10), nil
	case "enan", "en":
		return strconv.FormatInt(t.UnixNano(), 10), nil
	case "date", "d":
		return t.UTC().Format("2006-01-02"), nil
	case "datetime", "dt":
		return t.UTC().Format(time.RFC3339), nil
	default:
		return "", errors.New(fmt.Sprintf("destination unit '%v' is not supported", unit))
	}
}
