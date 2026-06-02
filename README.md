# gitPulse

本地 Git 提交时间分析工具，用来查看仓库的工作强度、加班比例、深夜提交、周末提交和团队贡献情况。

项目地址：`https://github.com/liyongjianok/notWork.git`

## 环境要求

- Go 1.21+
- Git 已安装，并且 `git --version` 可正常执行
- 要分析的目录必须是 Git 仓库

```powershell
go version
git --version
```

## 打包

在项目根目录执行：

```powershell
go build -o gitpulse.exe ./cmd/gitpulse
```

如果遇到 Go 缓存权限问题：

```powershell
$env:GOCACHE = Join-Path (Get-Location) ".gocache"
go build -o gitpulse.exe ./cmd/gitpulse
```

## 使用

分析当前仓库：

```powershell
.\gitpulse.exe
```

分析指定仓库：

```powershell
.\gitpulse.exe D:\path\to\repo
```

常用命令：

```powershell
.\gitpulse.exe --all-time
.\gitpulse.exe -y 2025
.\gitpulse.exe --since 2025-01-01 --until 2025-12-31
.\gitpulse.exe --self
.\gitpulse.exe --authors
.\gitpulse.exe --team
.\gitpulse.exe --heatmap
.\gitpulse.exe --export json --output report.json
.\gitpulse.exe --export csv --output report.csv
```

常用参数：

```powershell
.\gitpulse.exe --hours 09:30-18:30
.\gitpulse.exe --timezone +0800
.\gitpulse.exe --branch main
.\gitpulse.exe --author user@example.com
.\gitpulse.exe --exclude-author "*bot*"
.\gitpulse.exe --ignore-msg "WIP|temp|debug"
```

## 配置

生成默认配置：

```powershell
.\gitpulse.exe --init
```

默认配置文件名：

```text
.git-ot.yaml
```

也可以指定配置文件：

```powershell
.\gitpulse.exe --config .\my-config.yaml
```

## 验证

```powershell
go test ./...
go vet ./...
```

## 说明

- 当前版本会调用本机 `git` 命令读取提交历史。
- 分析结果只基于 commit 时间，不能代表完整工作量。
- 结果适合个人复盘、团队节奏观察和工程健康检查，不建议用于绩效或人事判断。
