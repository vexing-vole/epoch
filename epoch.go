package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) < 4 { //path + value + unit + to + unit
		fmt.Println("expected format is: epoch <value> <unit> to <unit>")
		fmt.Println("supported units are: date, datetime, esec, eday, emil")
		fmt.Println("- date: yyyy-MM-dd, like 2024-07-13")
		fmt.Println("- datetime: yyyy-MM-ddThh:mm:ssZ, as defined in RFC3339, like 2024-07-13T11:00:00+02:00")
		fmt.Println("- eday: epoch day, like 19917")
		fmt.Println("- esec: epoch second, like 1720861200")
		fmt.Println("- emil: epoch millisecond, like 1720861200000")
		fmt.Println("- enan: epoch nanosecond, like 1720861200000000000")
		fmt.Println("special value 'now' can be used in place of value and source unit, like: epoch now to date")
		return
	}

	sep := 0
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "to" {
			sep = i
		}
	}

	if sep <= 0 || sep == len(os.Args)-1 {
		fmt.Println("misplaced 'to'")
		return
	}

	value := os.Args[1]

	if len(os.Args) > 4 {
		for i := 2; i < sep-1; i++ {
			value += " " + os.Args[i]
		}
	}

	from := os.Args[sep-1]

	to := os.Args[sep+1]
	for i := sep + 2; i < len(os.Args); i++ {
		to += " " + os.Args[i]
	}

	var t time.Time

	if from == "now" {
		t = time.Now()
	} else if from == "date" {
		temp, err := time.Parse("2006-01-02", value)
		if err != nil {
			fmt.Println("date could not be parsed, expected format yyyy-MM-dd")
			return
		}
		t = temp
	} else if from == "datetime" {
		temp, err := time.Parse(time.RFC3339, value)
		if err != nil {
			fmt.Println("datetime could not be parsed, expected format yyyy-MM-ddThh:mm:ssZ")
			return
		}
		t = temp
	} else {
		number, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			fmt.Println("missing source unit or invalid value")
			return
		}

		switch from {
		case "eday":
			t = time.Unix(number*24*60*60, 0)
		case "esec":
			t = time.Unix(number, 0)
		case "emil":
			t = time.Unix(number/1000, number%1000*1000)
		case "enan":
			t = time.Unix(number/1000000000, number%1000000000)
		default:
			fmt.Println("source unit is unsupported")
			return
		}

	}

	var result string

	switch to {
	case "eday":
		result = strconv.FormatInt(t.Unix()/(24*60*60), 10)
	case "esec":
		result = strconv.FormatInt(t.Unix(), 10)
	case "emil":
		result = strconv.FormatInt(t.UnixMilli(), 10)
	case "enan":
		result = strconv.FormatInt(t.UnixNano(), 10)
	case "date":
		result = t.UTC().Format("2006-01-02")
	case "datetime":
		result = t.UTC().Format(time.RFC3339)
	default:
		fmt.Println("destination unit is unsupported")
		return
	}

	fmt.Println(result)
}
