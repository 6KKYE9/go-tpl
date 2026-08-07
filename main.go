package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// 匹配 {{name}} 形式的占位符
var placeholder = regexp.MustCompile(`\{\{\s*([\w.-]+)\s*\}\}`)

// 用给定的键值对渲染模板文本。
// 找不到的占位符保留原样（方便肉眼发现漏配）。
func render(tpl string, vars map[string]string) (string, []string) {
	var missing []string
	out := placeholder.ReplaceAllStringFunc(tpl, func(m string) string {
		name := placeholder.FindStringSubmatch(m)[1]
		if v, ok := vars[name]; ok {
			return v
		}
		missing = append(missing, name)
		return m
	})
	return out, missing
}

func main() {
	args := os.Args[1:]
	var kv []string
	file := ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-f" || args[i] == "--file":
			if i+1 < len(args) {
				file = args[i+1]
				i++
			}
		case args[i] == "-h" || args[i] == "--help":
			fmt.Println("go-tpl 渲染 {{key}} 占位符")
			fmt.Println("用法: go-tpl [-f 模板文件] KEY=VALUE KEY2=VALUE2 ...")
			fmt.Println("  不给 -f 就从标准输入读模板")
			return
		default:
			kv = append(kv, args[i])
		}
	}

	vars := map[string]string{}
	for _, p := range kv {
		if i := strings.Index(p, "="); i > 0 {
			vars[p[:i]] = p[i+1:]
		}
	}

	var tpl string
	if file != "" {
		data, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		tpl = string(data)
	} else {
		scanner := bufio.NewScanner(os.Stdin)
		var b strings.Builder
		for scanner.Scan() {
			b.WriteString(scanner.Text())
			b.WriteString("\n")
		}
		tpl = b.String()
	}

	out, missing := render(tpl, vars)
	fmt.Print(out)
	if len(missing) > 0 {
		fmt.Fprintf(os.Stderr, "警告: 未提供的变量 %v\n", missing)
		os.Exit(1)
	}
}
