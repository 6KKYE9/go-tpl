package main

import "testing"

func TestRender(t *testing.T) {
	out, missing := render("你好 {{name}}，来自 {{city}}", map[string]string{
		"name": "小明",
		"city": "北京",
	})
	want := "你好 小明，来自 北京"
	if out != want {
		t.Errorf("期望 %q, 得到 %q", want, out)
	}
	if len(missing) != 0 {
		t.Errorf("不应有缺失变量, 得到 %v", missing)
	}
}

func TestRenderMissing(t *testing.T) {
	out, missing := render("a{{x}}b{{y}}c", map[string]string{"x": "1"})
	if len(missing) != 1 || missing[0] != "y" {
		t.Errorf("缺失应记录 y, 得到 %v", missing)
	}
	if out != "a1b{{y}}c" {
		t.Errorf("缺失占位符应保留原样, 得到 %q", out)
	}
}

func TestRenderWhitespace(t *testing.T) {
	out, _ := render("{{ name }}", map[string]string{"name": "z"})
	if out != "z" {
		t.Errorf("占位符内空白应被忽略, 得到 %q", out)
	}
}
