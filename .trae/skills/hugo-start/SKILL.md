---
name: "hugo-start"
description: "Starts the Hugo development server for the blog. Invoke when user asks to start, run, or launch the Hugo project."
---

# Hugo Start

启动 Hugo 开发服务器，预览博客网站。

## 使用场景

- 用户要求"启动项目"、"启动服务器"、"运行项目"
- 需要本地预览博客更改

## 执行步骤

### 1. 进入项目目录

```bash
cd d:/download/hugo_extended_0.159.1_windows-amd64/test
```

### 2. 启动 Hugo 服务器

```bash
../hugo server
```

Hugo 二进制文件位于上级目录，需要使用相对路径调用。

### 3. 访问网站

启动成功后，访问地址：`http://localhost:1313/`

## 预期输出

```
hugo v0.159.1-86c7d3afacab79dc53325602d77ef884b7570268+extended windows/amd64
...
Web Server is available at http://localhost:1313/ (bind address 127.0.0.1)
Press Ctrl+C to stop
```

## 注意事项

- 服务器会持续运行，监听文件更改并自动重新构建
- 按 `Ctrl+C` 可停止服务器
- 确保端口 1313 未被占用