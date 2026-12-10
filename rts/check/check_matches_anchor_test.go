package check

import "testing"

func TestReadsAsPrefixSearch(t *testing.T) {
	fires := []string{
		`^#{1,6}\s`,
		`^foo`,
		`^foo|bar`,
		`(?i)^foo`,
		`^\$`,
		`^foo\)`,
		`^a\.*`,
		`^\\`,
	}
	quiet := []string{
		``,
		`^`,
		`foo`,
		`#{1,6}\s`,
		`^foo$`,
		`^(a|b)$`,
		`^(foo$)`,
		`^foo\z`,
		`^foo.*`,
		`^foo.+`,
		`^foo.*?`,
		`(?m)^foo`,
		`(?im)^foo`,
		`^foo\\$`,
	}
	for _, p := range fires {
		if !readsAsPrefixSearch(p) {
			t.Errorf("%q should read as a prefix search", p)
		}
	}
	for _, p := range quiet {
		if readsAsPrefixSearch(p) {
			t.Errorf("%q should stay quiet", p)
		}
	}
}
