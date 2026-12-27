package strongs_test

import (
	"errors"
	"testing"

	strongs "github.com/coreyhaines31/go-strongs"
)

func hebrew(n int) strongs.ID { return strongs.ID{Language: strongs.Hebrew, Number: n} }
func greek(n int) strongs.ID  { return strongs.ID{Language: strongs.Greek, Number: n} }

func TestParseAcceptsAnyCaseAndLeadingZeros(t *testing.T) {
	cases := []struct {
		text string
		lang strongs.Language
		want strongs.ID
	}{
		{"H430", strongs.AnyLanguage, hebrew(430)},
		{"H0430", strongs.AnyLanguage, hebrew(430)},
		{"h00430", strongs.AnyLanguage, hebrew(430)},
		{"G26", strongs.AnyLanguage, greek(26)},
		{"g0026", strongs.AnyLanguage, greek(26)},
		{"  G3056 ", strongs.AnyLanguage, greek(3056)},
		{"\tH1\r\n", strongs.AnyLanguage, hebrew(1)},
		// A bare number takes the language passed in.
		{"430", strongs.Hebrew, hebrew(430)},
		{"0026", strongs.Greek, greek(26)},
		{"G26", strongs.Greek, greek(26)},
		// Leading zeros do not count toward the five-digit limit.
		{"H0000008674", strongs.AnyLanguage, hebrew(8674)},
		{"G99999", strongs.AnyLanguage, greek(99999)},
	}
	for _, c := range cases {
		got, err := strongs.ParseWith(c.text, c.lang)
		if err != nil || got != c.want {
			t.Errorf("ParseWith(%q, %v) = %v, %v; want %v", c.text, c.lang, got, err, c.want)
		}
	}
}

func TestParseNamesTheProblem(t *testing.T) {
	cases := []struct {
		text string
		lang strongs.Language
		want strongs.Problem
	}{
		{"", strongs.AnyLanguage, strongs.ProblemEmpty},
		{"   ", strongs.AnyLanguage, strongs.ProblemEmpty},
		{"430", strongs.AnyLanguage, strongs.ProblemNoLanguage},
		{"H", strongs.AnyLanguage, strongs.ProblemNotANumber},
		{"X430", strongs.AnyLanguage, strongs.ProblemNotANumber},
		{"H43a", strongs.AnyLanguage, strongs.ProblemNotANumber},
		{"H-1", strongs.AnyLanguage, strongs.ProblemNotANumber},
		{"HG1", strongs.AnyLanguage, strongs.ProblemNotANumber},
		{"H 430", strongs.AnyLanguage, strongs.ProblemNotANumber},
		{"H٣", strongs.AnyLanguage, strongs.ProblemNotANumber},
		{"\v430", strongs.Hebrew, strongs.ProblemNotANumber},
		{"H0", strongs.AnyLanguage, strongs.ProblemZero},
		{"G0000", strongs.AnyLanguage, strongs.ProblemZero},
		{"0", strongs.Greek, strongs.ProblemZero},
		{"H123456", strongs.AnyLanguage, strongs.ProblemTooLong},
		{"H99999999999999999999999", strongs.AnyLanguage, strongs.ProblemTooLong},
		{"H430", strongs.Greek, strongs.ProblemLanguageConflict},
		{"abc", strongs.Greek, strongs.ProblemNotANumber},
	}
	for _, c := range cases {
		_, err := strongs.ParseWith(c.text, c.lang)
		var e *strongs.InvalidNumberError
		if !errors.As(err, &e) || e.Problem != c.want || e.Input != c.text {
			t.Errorf("ParseWith(%q, %v) error = %v; want problem %d", c.text, c.lang, err, c.want)
		}
	}
}

func TestIDForms(t *testing.T) {
	cases := []struct {
		id            strongs.ID
		short, padded string
	}{
		{hebrew(430), "H430", "H0430"},
		{greek(26), "G26", "G0026"},
		{hebrew(1), "H1", "H0001"},
		{hebrew(8674), "H8674", "H8674"},
		{hebrew(12345), "H12345", "H12345"},
	}
	for _, c := range cases {
		if got := c.id.String(); got != c.short {
			t.Errorf("%#v.String() = %q, want %q", c.id, got, c.short)
		}
		if got := c.id.Padded(); got != c.padded {
			t.Errorf("%#v.Padded() = %q, want %q", c.id, got, c.padded)
		}
	}
}

func TestErrorMessageQuotesInput(t *testing.T) {
	e := &strongs.InvalidNumberError{Input: "430", Problem: strongs.ProblemNoLanguage}
	if got, want := e.Error(), `"430" has no H or G prefix; pass --hebrew or --greek`; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
