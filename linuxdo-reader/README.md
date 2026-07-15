# linuxdo-reader

读取 [Linux.do](https://linux.do) 论坛帖子，无需登录。通过 WebBridge 浏览器会话绕过 Cloudflare 防护，获取全部帖子内容并以 JSON 或 Markdown 输出。

## 安装

```bash
cd linuxdo-reader
go build -o linuxdo-reader .
```

## 前置条件

需要 [kimi-webbridge](https://www.kimi.com/features/webbridge) 在运行：

```bash
~/.kimi-webbridge/bin/kimi-webbridge status
```

如果没在运行：

```bash
~/.kimi-webbridge/bin/kimi-webbridge start
```

## 使用

```bash
# JSON 输出（默认）
linuxdo-reader read 'https://linux.do/t/topic/46436'

# Markdown dump
linuxdo-reader read 'https://linux.do/t/46436' --format markdown

# 写入文件
linuxdo-reader read 'https://linux.do/t/topic/46436' -o topic.md --format markdown
```

## 输出格式

### JSON

```json
{
  "ok": true,
  "data": {
    "title": "...",
    "url": "https://linux.do/t/topic/46436",
    "author": "neo6",
    "created_at": "2024-04-02T07:56:47Z",
    "posts_count": 42,
    "fetched": 42,
    "views": 1030,
    "like_count": 99,
    "posts": [
      {
        "post_number": 1,
        "username": "neo6",
        "content": "帖子纯文本内容...",
        "content_html": "<p>原始 HTML...</p>",
        "created_at": "2024-04-02T07:56:47Z",
        "like_count": 0,
        "reply_count": 0,
        "reads": 2533
      }
    ]
  }
}
```

### Markdown

```markdown
# 帖子标题

> **来源**: https://linux.do/t/topic/46436
> **作者**: neo6 | **发布于**: 2024-04-02
> **帖子数**: 42 (已获取 42) | **浏览**: 1030 | **点赞**: 99

## 目录

- [Post #1] 帖子摘要 (`neo6`)
- [Post #2] ...

---

### Post #1

**@neo6** · 2024-04-02 07:56 · 👍 0

帖子内容...
```

## 工作原理

1. **WebBridge navigate** — 在浏览器中打开帖子页面，获取 Cloudflare cookies
2. **fetch `?page=0`** — 获取元数据和前 20 条帖子
3. **fetch `?page=2,3,...`** — 增量获取剩余帖子，自动去重
4. **输出** — JSON 结构化数据或 Markdown dump

全部请求走浏览器上下文，不经过本机 curl，避免 Cloudflare 限速。

## 项目结构

```
linuxdo-reader/
├── main.go                 # 入口
├── cmd/
│   ├── root.go             # 根命令
│   └── read.go             # read 子命令
└── internal/
    ├── model/topic.go      # 数据结构
    ├── browser/client.go   # WebBridge 客户端
    ├── fetch/reader.go     # 抓取逻辑
    └── output/             # JSON + Markdown 输出
```

## 许可

MIT
