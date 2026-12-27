# go-tpl

配置文件里几个值每次部署都要手动替换，用 sed 又怕误伤别处。

轻量模板渲染，零依赖。把 `{{key}}` 形式的占位符替换成给定值。

## 用法

```bash
echo "你好 {{name}}" | go-tpl name=小明
go-tpl -f config.tpl DB=localhost PORT=5432
```

占位符里的空格会被忽略（`{{ name }}` 等同 `{{name}}`）。没提供的变量保留 `{{原样}}` 打到输出，并在标准错误报警、退出码 1，方便在配置文件渲染前发现漏配。比 `envsubst` 更可控，且不用 export 环境变量。
