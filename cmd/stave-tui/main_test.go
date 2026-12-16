package main

import (
	"strings"
	"testing"
)

func TestExecute(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{"-h"}, 0}, {[]string{"--help"}, 0},
		{[]string{"-v"}, 0}, {[]string{"--version"}, 0},
		{[]string{"--unknown"}, 2}, {[]string{"file"}, 2}, {[]string{"--help", "extra"}, 2},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			var out, errs strings.Builder
			if code := execute(tc.args, &out, &errs); code != tc.code {
				t.Fatalf("exit %d, want %d", code, tc.code)
			}
			if tc.code == 2 {
				if out.Len() != 0 || !strings.Contains(errs.String(), "参数无效") || !strings.Contains(errs.String(), "--help") {
					t.Fatalf("stdout %q stderr %q", out.String(), errs.String())
				}
				return
			}
			if errs.Len() != 0 {
				t.Fatal(errs.String())
			}
			if strings.Contains(tc.args[0], "v") {
				if out.String() != "stave-tui "+version+"\n" {
					t.Fatal(out.String())
				}
				return
			}
			for _, want := range []string{"Usage", "用法", "-h, --help", "-v, --version", "显示版本号"} {
				if !strings.Contains(out.String(), want) {
					t.Errorf("missing %q", want)
				}
			}
		})
	}
}
