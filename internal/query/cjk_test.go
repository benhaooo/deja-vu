package query

import (
	"slices"
	"testing"
)

// A bigram the slide made across a word boundary carries a particle at its
// edge; framing words are content runes the edge rule cannot see.
func TestCJKNoiseBigram(t *testing.T) {
	noise := []string{"修的", "少了", "时是", "锁之", "么修", "的话", "了解", "上次", "帮我", "看下", "什么", "這個"}
	for _, tok := range noise {
		if !CJKNoiseBigram(tok) {
			t.Errorf("CJKNoiseBigram(%q) = false, want true", tok)
		}
	}
	content := []string{"死锁", "超时", "数据", "缓存", "路由", "并发", "目录", "redis", "死锁问题", "锁"}
	for _, tok := range content {
		if CJKNoiseBigram(tok) {
			t.Errorf("CJKNoiseBigram(%q) = true, want false", tok)
		}
	}
}

func TestSplitUnspacedRuns(t *testing.T) {
	cases := map[string][]string{
		"redis":        {"redis"},
		"超时":           {"超时"},
		"redis超时":      {"redis", "超时"},
		"装订v2计数":       {"装订", "v2", "计数"},
		"config.yaml里": {"config.yaml", "里"},
		"...":          {"..."},
		"-redis-超时-":   {"-redis-", "超时-"},
		"api返回404，ok吗": {"api", "返回", "404，ok", "吗"},
	}
	for in, want := range cases {
		if got := splitUnspacedRuns(in); !slices.Equal(got, want) {
			t.Errorf("splitUnspacedRuns(%q) = %q, want %q", in, got, want)
		}
	}
	if got := Tokens("redis超时 config.yaml里"); !slices.Equal(got, []string{"redis", "超时", "config.yaml", "里"}) {
		t.Errorf("Tokens = %q", got)
	}
}
