# AGENTS.md

## 特别注意，你应该充分的查询和阅读文档之后再开始编码
## 为了保证代码质量，请评估某个模块是否应该被提升，你应该积极的提取模块，然后将这个模块的相关功能写到 /vibeDocs下面，在每次编码前应该查询文档如果有可用的模块就直接使用不要重复编码。

## 项目目标

构建一个跨平台 Emby 客户端播放器（Windows / macOS / Linux），核心能力为：

- 连接 Emby Server 获取媒体资源
- 使用 mpv 作为唯一播放内核（通过 IPC 控制）
- 提供现代桌面 UI（Wails + React）
- 后期可能会扩展多个播放源比如SMB WebDav IPTV等

---

## 技术栈

### 前端
- TypeScript
- React
- Ant Design (antd)

### 桌面框架
- Wails

### 后端
- Go

### 播放器
- mpv（通过 IPC socket 控制）

---

## 核心架构
React (UI Layer)
↓ Wails Bridge (RPC)
Go Backend (Service Layer)
↓
MPV IPC Controller
↓
mpv process

---

## mpv 控制方式（强约束）

本项目 **必须使用 mpv IPC socket**，禁止直接嵌入解码逻辑。

### 通信方式：
- JSON IPC protocol
- Unix Socket / Named Pipe

### Go 负责：
- 启动 mpv 进程
- 创建 IPC socket
- 发送 JSON command
- 监听状态变化

### 前端禁止：
- ❌ 不允许直接访问 mpv
- ❌ 不允许绕过 Go 层

---

## Emby 模块

使用 Emby Server API：

约束：
- 只做 API wrapper
- 不参与播放逻辑

---

## 前端（React + Antd）规范

### 规则
- UI 只负责展示和触发事件
- 所有播放逻辑必须调用 Wails Go API
- 禁止在前端直接处理媒体流

---

## Go Backend 规范

职责划分：

### 1. Emby Service
- API 调用
- 数据结构转换

### 2. Player Service
- mpv 进程管理
- IPC 通信封装
- 播放状态管理

### 3. Wails Bridge Layer
- 暴露给前端的方法
- 仅做参数转发

---

## mpv IPC 规范

必须支持：

- loadfile
- pause / resume
- seek
- volume control
- track/audio/subtitle 切换
